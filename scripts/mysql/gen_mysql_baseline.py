#!/usr/bin/env python3
"""Generate the MySQL 8.0 / GoldenDB 6.1 baseline migration from a PostgreSQL
schema dump.

Usage:
  1. Apply every migration in migrations/versioned to a PostgreSQL instance
     with `app.skip_embedding=true` (embeddings/pgvector are not part of the
     MySQL schema; vector retrieval is served by Milvus and friends).
  2. pg_dump -U postgres -d <db> --schema-only --no-owner --no-privileges > pg_schema.sql
  3. python3 scripts/mysql/gen_mysql_baseline.py pg_schema.sql \
         migrations/mysql/000000_init.up.sql migrations/mysql/000000_init.down.sql

Conversions applied:
  - jsonb -> JSON (defaults -> JSON_ARRAY()/JSON_OBJECT()/CAST AS JSON)
  - serial/sequence-backed columns -> AUTO_INCREMENT (keyed)
  - timestamp with time zone -> DATETIME(6), boolean -> TINYINT(1), text -> LONGTEXT,
    bytea -> LONGBLOB, uuid_generate_v4() -> (UUID())
  - no extensions / functions / triggers (MySQL migrations create no triggers;
    chunk_images is maintained by the application)
  - pgvector columns (vector/halfvec/hnsw) are dropped
  - partial unique indexes -> functional unique index with IF(pred, col, NULL)
  - partial non-unique indexes -> plain index (predicate dropped)
  - GIN / trigram / expression indexes are skipped (reported)
  - tables: ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
  - initial data / sequence starts matching fresh PostgreSQL migrations:/n    model_catalog_configs seed row, AUTO_INCREMENT starts for tenants,
    chunks.seq_id and knowledge_tags.seq_id
"""
import hashlib
import re
import sys

src, out_up, out_down = sys.argv[1:4]
raw = open(src, encoding="utf-8").read()
lines = [l for l in raw.splitlines() if not l.lstrip().startswith("--")]
text = "\n".join(lines)

warnings = []


def warn(msg):
    warnings.append(msg)


# ---------------------------------------------------------------------------
# sequence-backed (AUTO_INCREMENT) columns
# ---------------------------------------------------------------------------
auto_inc = set()
for m in re.finditer(r"ALTER SEQUENCE public\.\w+ OWNED BY public\.(\w+)\.(\w+);", text):
    auto_inc.add((m.group(1), m.group(2)))
for m in re.finditer(
    r"ALTER TABLE ONLY public\.(\w+)\s+ALTER COLUMN (\w+) SET DEFAULT nextval\('public\.\w+'::regclass\);",
    text,
):
    auto_inc.add((m.group(1), m.group(2)))

# drop objects we do not translate
text = re.sub(r"CREATE FUNCTION .*?\n\$\$;\n", "\n", text, flags=re.S)
text = re.sub(r"CREATE TRIGGER .*?;\n", "\n", text)
text = re.sub(r"ALTER SEQUENCE .*?;\n", "", text)
text = re.sub(r"CREATE SEQUENCE .*?;\n", "", text)
text = re.sub(r"CREATE EXTENSION .*?;\n", "", text)
text = re.sub(r"COMMENT ON .*?;\n", "", text, flags=re.S)
text = re.sub(r"^SET .*?;\n", "", text, flags=re.M)
text = re.sub(r"^SELECT pg_catalog\..*?;\n", "", text, flags=re.M)
text = re.sub(r"ALTER TABLE ONLY public\.\w+\s+ALTER COLUMN \w+ SET DEFAULT nextval\(.*?\);\n", "", text)
text = re.sub(r"ALTER TABLE ONLY public\.\w+\s+OWNER TO .*?;\n", "", text)
text = re.sub(r"ALTER TABLE ONLY public\.\w+\s+ALTER COLUMN \w+ (?:SET|DROP) (?:DEFAULT|NOT NULL).*?;\n", "", text)

# ---------------------------------------------------------------------------
# expression conversion helpers
# ---------------------------------------------------------------------------
CAST_RE = re.compile(
    r"::(?:character varying(?:\(\d+\))?|character\(\d+\)|text\[\]|character varying\[\]|"
    r"text|jsonb|json|boolean|integer|bigint|smallint|numeric|double precision|real|"
    r"regclass|timestamptz|timestamp(?: with(?:out)? time zone)?|uuid|name|bpchar)"
)


def strip_casts(expr: str) -> str:
    expr = re.sub(r"::character varying(?:\(\d+\))?\[\]", "", expr)
    expr = re.sub(r"::text\[\]", "", expr)
    return CAST_RE.sub("", expr)


def split_top_level(s: str, sep: str = ","):
    parts, depth, cur, quote = [], 0, [], None
    i = 0
    while i < len(s):
        ch = s[i]
        if quote:
            cur.append(ch)
            if ch == quote:
                if i + 1 < len(s) and s[i + 1] == quote:
                    cur.append(s[i + 1])
                    i += 1
                else:
                    quote = None
            i += 1
            continue
        if ch in "'\"":
            quote = ch
            cur.append(ch)
        elif ch == "(":
            depth += 1
            cur.append(ch)
        elif ch == ")":
            depth -= 1
            cur.append(ch)
        elif ch == sep and depth == 0:
            parts.append("".join(cur).strip())
            cur = []
        else:
            cur.append(ch)
        i += 1
    tail = "".join(cur).strip()
    if tail:
        parts.append(tail)
    return parts


def pg_expr_to_mysql(expr: str) -> str:
    e = strip_casts(expr)

    # = ANY (ARRAY[...]) -> IN (...)
    def any_repl(m):
        items = [strip_casts(x.strip()) for x in split_top_level(m.group(1))]
        return "IN (" + ", ".join(items) + ")"

    e = re.sub(
        r"=\s*ANY\s*\(\s*\(?\s*ARRAY\[(.*?)\]\s*\)?\s*\)",
        any_repl,
        e,
        flags=re.S,
    )
    e = re.sub(r"\bpublic\.", "", e)
    e = re.sub(r"\s+", " ", e).strip()
    return e


def bt(name: str) -> str:
    return "`" + name.replace("`", "``") + "`"


# InnoDB max key length is 3072 bytes; utf8mb4 costs 4 bytes/char. A few
# PostgreSQL unique indexes over long varchar columns exceed it, so the long
# text columns use a prefix length (values are short in practice: ids, env var
# names, normalized memory topics).
KEY_PREFIX_OVERRIDES = {
    ("memory_topic_stats", "idx_mem_topic_scope"): {"normalized_key": 191},
    ("tenant_user_env_vars", "uq_user_env_var"): {"principal_id": 191, "name": 191},
}

# Initial sequence values established by the PostgreSQL migrations on a fresh
# database (not just schema):
#   - 000000_init.up.sql: tenants_id_seq RESTART WITH 10000
#   - 000010_add_seq_id.up.sql: chunks_seq_id_seq START WITH 100000000,
#                              knowledge_tags_seq_id_seq START WITH 10000000
AUTO_INCREMENT_STARTS = {
    "tenants": 10000,
    "chunks": 100000000,
    "knowledge_tags": 10000000,
}

# Seed rows inserted by the PostgreSQL migrations on a fresh database.
# 000111_model_catalog_config.up.sql:
#   INSERT INTO model_catalog_configs (id, version, overlay, history)
#   VALUES (1, 0, '{"providers":{}}', '[]') ON CONFLICT DO NOTHING;
SEED_SQL = [
    "INSERT IGNORE INTO `model_catalog_configs` "
    "(`id`, `version`, `overlay`, `history`, `updated_by`, `updated_at`) "
    "VALUES (1, 0, CAST('{\"providers\":{}}' AS JSON), CAST('[]' AS JSON), '', CURRENT_TIMESTAMP(6));",
]


def key_part(tname, col, desc=False, idx_name=None, prefix=None):
    if prefix is None:
        overrides = KEY_PREFIX_OVERRIDES.get((tname, idx_name), {}) if idx_name else {}
        prefix = overrides.get(col)
        if prefix is None and col_types.get(tname, {}).get(col) in ("LONGTEXT", "LONGBLOB"):
            prefix = 191
    expr = bt(col)
    if prefix:
        expr += "(" + str(prefix) + ")"
    if desc:
        expr += " DESC"
    return expr


def _varchar_len(t):
    m = re.match(r"VARCHAR\((\d+)\)", t)
    return int(m.group(1)) if m else None


def _col_bytes(tname, col, prefix):
    t = col_types.get(tname, {}).get(col, "")
    if prefix:
        return prefix * 4 + 1
    if t in ("LONGTEXT", "LONGBLOB"):
        return 766
    n = _varchar_len(t)
    if n is not None:
        return n * 4 + 2
    m = re.match(r"CHAR\((\d+)\)", t)
    if m:
        return int(m.group(1)) * 4
    return {
        "BIGINT": 8, "INT": 4, "SMALLINT": 2, "TINYINT(1)": 1,
        "DATETIME(6)": 8, "DATE": 3, "DOUBLE": 8, "FLOAT": 4,
    }.get(t, 16)


def build_key_parts(tname, idx_name, elems):
    prefixes = dict(KEY_PREFIX_OVERRIDES.get((tname, idx_name), {}))
    for col, _ in elems:
        if col_types.get(tname, {}).get(col) in ("LONGTEXT", "LONGBLOB"):
            prefixes.setdefault(col, 191)

    def total():
        return sum(_col_bytes(tname, c, prefixes.get(c)) for c, _ in elems)

    if total() > 3072:
        cands = [c for c, _ in elems if (_varchar_len(col_types.get(tname, {}).get(c, "")) or 0) > 191 and c not in prefixes]
        cands.sort(key=lambda c: _varchar_len(col_types[tname][c]), reverse=True)
        for c in cands:
            prefixes[c] = 191
            if total() <= 3072:
                break
        warn(f"index {idx_name} on {tname}: applied prefixes {prefixes} to fit 3072 bytes")
        if total() > 3072:
            warn(f"index {idx_name} on {tname} still exceeds 3072 bytes after prefixes")
    return [key_part(tname, c, d, idx_name, prefixes.get(c)) for c, d in elems]


def shorten_ident(name: str) -> str:
    if len(name) <= 60:
        return name
    digest = hashlib.md5(name.encode()).hexdigest()[:6]
    return name[:50] + "_" + digest


# ---------------------------------------------------------------------------
# column / default conversion
# ---------------------------------------------------------------------------
PG_TYPE_RE = re.compile(
    r"^(character varying(?:\(\d+\))?|character\(\d+\)|bigint|integer|smallint|"
    r"text|jsonb|json|boolean|timestamp(?:\(\d\))? (?:with|without) time zone|"
    r"double precision|real|numeric(?:\([\d,]+\))?|bytea|"
    r"(?:public\.)?(?:vector|halfvec)(?:\(\d+\))?|public\.(?:vector|halfvec)|"
    r"uuid|date)\s*(.*)$"
)


def map_type(t: str):
    t = t.strip()
    if re.match(r"^(?:public\.)?(?:vector|halfvec)(?:\(\d+\))?$", t) or t in ("public.vector", "public.halfvec"):
        return None
    if t == "character varying":
        return "VARCHAR(255)"
    m = re.match(r"character varying\((\d+)\)$", t)
    if m:
        return f"VARCHAR({m.group(1)})"
    m = re.match(r"character\((\d+)\)$", t)
    if m:
        return f"CHAR({m.group(1)})"
    if t in ("bigint", "integer", "smallint"):
        return {"bigint": "BIGINT", "integer": "INT", "smallint": "SMALLINT"}[t]
    if t == "text":
        return "LONGTEXT"
    if t in ("jsonb", "json"):
        return "JSON"
    if t == "boolean":
        return "TINYINT(1)"
    if "timestamp" in t and "time zone" in t:
        return "DATETIME(6)"
    if t == "bytea":
        return "LONGBLOB"
    if t == "double precision":
        return "DOUBLE"
    if t == "real":
        return "FLOAT"
    if t == "uuid":
        return "CHAR(36)"
    if t == "date":
        return "DATE"
    if t.startswith("numeric"):
        return "DECIMAL" + (t[len("numeric") :] or "(10,2)")
    return None


DEFAULT_PATTERNS = [
    (re.compile(r"^nextval\('public\.\w+'::regclass\)$"), "NEXTVAL"),
    (re.compile(r"^public\.uuid_generate_v4\(\)$"), "(UUID())"),
    (re.compile(r"^(?:now\(\)|CURRENT_TIMESTAMP)$"), "CURRENT_TIMESTAMP(6)"),
    (re.compile(r"^true$"), "1"),
    (re.compile(r"^false$"), "0"),
    (re.compile(r"^NULL::[a-zA-Z ]+(?:\(\d+\))?$"), "NULL"),
    (re.compile(r"^(.+)::jsonb$"), "JSON_LITERAL"),
    (re.compile(r"^(.+)::(?:character varying|text|character|bigint|integer|smallint|numeric|double precision|real)(?:\([\d,]+\))?$"), "STRIP_CAST"),
    (re.compile(r"^-?\d+(?:\.\d+)?$"), "RAW"),
]


def convert_default(expr: str, table: str, col: str):
    expr = expr.strip()
    for pattern, kind in DEFAULT_PATTERNS:
        m = pattern.match(expr)
        if not m:
            continue
        if kind == "NEXTVAL":
            auto_inc.add((table, col))
            return "AUTO_INCREMENT"
        if kind == "JSON_LITERAL":
            lit = m.group(1).strip()
            if lit == "'[]'":
                return "(JSON_ARRAY())"
            if lit == "'{}'":
                return "(JSON_OBJECT())"
            return f"(CAST({lit} AS JSON))"
        if kind == "STRIP_CAST":
            return m.group(1).strip()
        if kind == "RAW":
            return expr
        return kind
    if re.match(r"^-?\d+(?:\.\d+)?$", expr):
        return expr
    if expr in ("'[]'::jsonb",):
        return "(JSON_ARRAY())"
    warn(f"unhandled default for {table}.{col}: {expr}")
    return "NULL"


def split_column_line(line: str):
    """Return (name, rest) for a column definition line, or None for constraint lines."""
    s = line.strip().rstrip(",")
    if not s:
        return None
    if re.match(r"^(?:CONSTRAINT|PRIMARY KEY|UNIQUE|CHECK|FOREIGN KEY|EXCLUDE)\b", s, re.I):
        return None
    m = re.match(r'^(?:"([^"]+)"|([A-Za-z_][\w$]*))\s+(.*)$', s)
    if not m:
        return None
    return (m.group(1) or m.group(2), m.group(3))


def convert_column(table: str, name: str, rest: str):
    m = PG_TYPE_RE.match(rest)
    if not m:
        warn(f"unrecognized type for {table}.{name}: {rest}")
        return None
    pg_type, mods = m.group(1), m.group(2)
    mysql_type = map_type(pg_type)
    if mysql_type is None:
        if re.match(r"^(?:public\.)?(?:vector|halfvec)", pg_type):
            warn(f"dropped vector column {table}.{name} ({pg_type.strip()})")
            return None
        warn(f"unknown type {pg_type} for {table}.{name}")
        return None

    mods = mods.strip()
    not_null = False
    default = None
    # pull DEFAULT expression
    dm = re.search(r"\bDEFAULT\s+", mods)
    if dm:
        prefix = mods[: dm.start()].strip()
        rest_mods = mods[dm.end() :].strip()
        not_null = "NOT NULL" in prefix or "NOT NULL" in rest_mods
        # default expression ends at NOT NULL / NULL / end
        end = len(rest_mods)
        for marker in (" NOT NULL", " NULL"):
            idx = rest_mods.find(marker)
            if idx != -1:
                end = min(end, idx)
        default_expr = rest_mods[:end].strip()
        tail = rest_mods[end:].strip()
        if "NOT NULL" in tail:
            not_null = True
        if tail and tail not in ("NOT NULL", "NULL"):
            warn(f"unhandled modifiers for {table}.{name}: {tail!r}")
        if " NOT NULL" in prefix or prefix == "NOT NULL":
            not_null = True
        if prefix and prefix not in ("NOT NULL",):
            warn(f"unhandled prefix modifiers for {table}.{name}: {prefix!r}")
        default = convert_default(default_expr, table, name)
    else:
        if "NOT NULL" in mods:
            not_null = True
        leftover = mods.replace("NOT NULL", "").replace("NULL", "").strip()
        if leftover:
            warn(f"unhandled modifiers for {table}.{name}: {leftover!r}")

    if (table, name) in auto_inc:
        if mysql_type == "BIGINT" or mysql_type == "INT" or mysql_type == "SMALLINT":
            mysql_type = "BIGINT" if mysql_type == "BIGINT" else "INT"
        # auto_increment needs to be in the column definition
    if default is not None and mysql_type in ("LONGTEXT", "LONGBLOB", "JSON"):
        if default not in ("NULL", "AUTO_INCREMENT") and not default.startswith("("):
            default = "(" + default + ")"

    parts = [bt(name), mysql_type]
    if not_null or (table, name) in auto_inc:
        parts.append("NOT NULL")
    if (table, name) in auto_inc:
        parts.append("AUTO_INCREMENT")
    elif default is not None:
        parts.append("DEFAULT " + default)
    return " ".join(parts)


# ---------------------------------------------------------------------------
# CREATE TABLE
# ---------------------------------------------------------------------------
tables = {}
col_types = {}
table_checks = {}
table_order = []

table_re = re.compile(r"CREATE TABLE public\.(\w+) \((.*?)\n\);", re.S)
for m in table_re.finditer(text):
    tname, body = m.group(1), m.group(2)
    table_order.append(tname)
    cols, checks = [], []
    for raw_line in body.splitlines():
        s = raw_line.strip().rstrip(",")
        if not s:
            continue
        if s.upper().startswith("CONSTRAINT "):
            cm = re.match(r"CONSTRAINT\s+(\w+)\s+CHECK\s*\((.*)\)$", s, re.S)
            if cm:
                checks.append((cm.group(1), pg_expr_to_mysql(cm.group(2))))
            else:
                warn(f"unhandled table constraint in {tname}: {s[:80]}")
            continue
        parsed = split_column_line(raw_line)
        if not parsed:
            warn(f"unparsed line in {tname}: {s[:80]}")
            continue
        name, rest = parsed
        coldef = convert_column(tname, name, rest)
        if coldef:
            cols.append(coldef)
            col_types.setdefault(tname, {})[name] = coldef.split()[1]
    tables[tname] = cols
    table_checks[tname] = checks
    if not cols:
        warn(f"table {tname} has no columns after conversion")

remaining = table_re.sub("", text)

# ---------------------------------------------------------------------------
# ALTER TABLE ... ADD CONSTRAINT ...
# ---------------------------------------------------------------------------
pk = {}
uniques = {}
fks = []
check_alts = []

alter_re = re.compile(r"ALTER TABLE ONLY public\.(\w+)\s+ADD CONSTRAINT (\w+) (.*?);\n", re.S)
for m in alter_re.finditer(remaining):
    tname, cname, body = m.group(1), m.group(2), m.group(3).strip()
    if body.startswith("PRIMARY KEY"):
        cm = re.match(r"PRIMARY KEY \((.*)\)$", body)
        pk[tname] = [c.strip().strip('"') for c in split_top_level(cm.group(1))]
    elif body.startswith("UNIQUE"):
        cm = re.match(r"UNIQUE \((.*)\)$", body)
        uniques.setdefault(tname, []).append((shorten_ident(cname), [c.strip().strip('"') for c in split_top_level(cm.group(1))]))
    elif body.startswith("FOREIGN KEY"):
        fm = re.match(
            r"FOREIGN KEY \((.*?)\) REFERENCES public\.(\w+)\((.*?)\)(.*)$", body, re.S
        )
        if fm:
            cols = [c.strip().strip('"') for c in split_top_level(fm.group(1))]
            rt = fm.group(2)
            rcols = [c.strip().strip('"') for c in split_top_level(fm.group(3))]
            actions = fm.group(4).strip()
            fks.append((tname, shorten_ident(cname), cols, rt, rcols, actions))
        else:
            warn(f"unparsed FK on {tname}: {body[:100]}")
    elif body.startswith("CHECK"):
        cm = re.match(r"CHECK \((.*)\)$", body, re.S)
        check_alts.append((tname, cname, pg_expr_to_mysql(cm.group(1))))
    elif body.startswith("NOT VALID") or "CHECK" in body:
        warn(f"unhandled alter on {tname}: {body[:100]}")
    else:
        warn(f"unhandled alter on {tname}: {body[:100]}")

# ---------------------------------------------------------------------------
# CREATE INDEX
# ---------------------------------------------------------------------------
indexes = []  # (table, sql_or_None, description)
index_re = re.compile(
    r"CREATE (UNIQUE )?INDEX (\w+) ON public\.(\w+) USING (\w+) \(", re.S
)
pos = 0
while True:
    m = index_re.search(remaining, pos)
    if not m:
        break
    unique = bool(m.group(1))
    iname, tname, method = m.group(2), m.group(3), m.group(4)
    # find balanced end of column list
    i = m.end()
    depth = 1
    start_cols = i
    while i < len(remaining) and depth > 0:
        ch = remaining[i]
        if ch == "(":
            depth += 1
        elif ch == ")":
            depth -= 1
        i += 1
    cols_expr = remaining[start_cols : i - 1]
    # find end of statement
    semi = remaining.find(";", i)
    tail = remaining[i:semi].strip()
    pos = semi + 1

    where = None
    if tail.upper().startswith("WHERE "):
        where = tail[6:].strip()
    elif tail:
        warn(f"unhandled index tail on {iname}: {tail[:60]}")

    if method.lower() != "btree":
        warn(f"skipped {method} index {iname} on {tname}")
        continue

    raw_elems = split_top_level(cols_expr)
    elems = []
    has_expr = False
    for el in raw_elems:
        el = el.strip()
        el = re.sub(r"\s+(?:text_pattern_ops|varchar_pattern_ops|bpchar_pattern_ops)\b", "", el)
        # detect expression element (contains parens or operators outside quotes)
        if "(" in el.replace('"', "") or "->>" in el or "::" in el or "lower(" in el.lower():
            has_expr = True
            elems.append(("expr", el))
            continue
        desc = False
        if re.search(r"\s+DESC$", el, re.I):
            desc = True
            el = re.sub(r"\s+DESC$", "", el, flags=re.I)
        elif re.search(r"\s+ASC$", el, re.I):
            el = re.sub(r"\s+ASC$", "", el, flags=re.I)
        el = el.strip().strip('"')
        elems.append(("col", (el, desc)))

    if has_expr:
        if unique:
            warn(f"MANUAL REVIEW unique expression index: {iname} on {tname}: {cols_expr} {('WHERE '+where) if where else ''}")
        else:
            warn(f"skipped expression index {iname} on {tname}: {cols_expr[:80]}")
        continue

    idx_name = shorten_ident(iname)
    if where:
        cond = pg_expr_to_mysql(where)
        if unique:
            parts = []
            for _, (col, desc) in elems:
                if desc:
                    warn(f"DESC in partial unique index {iname} ignored")
                parts.append(f"(IF({cond}, {bt(col)}, NULL))")
            sql = f"  UNIQUE KEY {bt(idx_name)} ({', '.join(parts)})"
        else:
            parts = build_key_parts(tname, idx_name, [(col, desc) for _, (col, desc) in elems])
            sql = f"  KEY {bt(idx_name)} ({', '.join(parts)})"
    else:
        if unique:
            for _, (col, desc) in elems:
                if col_types.get(tname, {}).get(col) in ("LONGTEXT", "LONGBLOB"):
                    warn(f"unique index on LONGTEXT column {tname}.{col} ({idx_name})")
        parts = build_key_parts(tname, idx_name, [(col, desc) for _, (col, desc) in elems])
        kw = "UNIQUE KEY" if unique else "KEY"
        sql = f"  {kw} {bt(idx_name)} ({', '.join(parts)})"
    indexes.append((tname, sql))

# ---------------------------------------------------------------------------
# compose DDL
# ---------------------------------------------------------------------------
out = []
out.append("-- MySQL 8.0 / GoldenDB 6.1 baseline schema.")
out.append("-- Generated by scripts/mysql/gen_mysql_baseline.py from the PostgreSQL")
out.append("-- versioned migrations (embeddings/pgvector tables excluded).")
out.append("-- Conventions: ENGINE=InnoDB, utf8mb4_bin (case-sensitive, matching")
out.append("-- GoldenDB 6.1 defaults), DATETIME(6) stored in UTC.")
out.append("")

idx_by_table = {}
for tname, sql in indexes:
    idx_by_table.setdefault(tname, []).append(sql)

for tname in table_order:
    cols = list(tables[tname])
    defs = list(cols)
    if tname in pk:
        pkcols = pk[tname]
        for c in pkcols:
            if (tname, c) in auto_inc:
                pass
        defs.append("  PRIMARY KEY (" + ", ".join(bt(c) for c in pkcols) + ")")
    else:
        warn(f"table {tname} has no primary key")
    for uname, ucols in uniques.get(tname, []):
        defs.append(f"  UNIQUE KEY {bt(uname)} (" + ", ".join(bt(c) for c in ucols) + ")")
    # auto_increment column must be a key; seq_id style columns rely on idx_chunks_seq_id
    for c in [c for c in pk[tname]] if tname in pk else []:
        pass
    for cname, cexpr in table_checks.get(tname, []):
        defs.append(f"  CONSTRAINT {bt(cname)} CHECK ({cexpr})")
    for cname, cname2, cexpr in check_alts:
        if cname == tname:
            defs.append(f"  CONSTRAINT {bt(cname2)} CHECK ({cexpr})")
    defs.extend(idx_by_table.get(tname, []))
    out.append(f"CREATE TABLE {bt(tname)} (")
    out.append(",\n".join(defs))
    table_opts = ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin"
    if tname in AUTO_INCREMENT_STARTS:
        table_opts += f" AUTO_INCREMENT={AUTO_INCREMENT_STARTS[tname]}"
    out.append(table_opts + ";")
    out.append("")

# secondary indexes for tables unknown? all indexes appended above via idx_by_table

for tname, cname, cols, rt, rcols, actions in fks:
    actions = re.sub(r"\s+", " ", actions).strip()
    act = (" " + actions) if actions else ""
    out.append(
        f"ALTER TABLE {bt(tname)} ADD CONSTRAINT {bt(cname)} FOREIGN KEY ("
        + ", ".join(bt(c) for c in cols)
        + f") REFERENCES {bt(rt)} ("
        + ", ".join(bt(c) for c in rcols)
        + ")"
        + act
        + ";"
    )

out.append("")
out.append("-- Initial data seeded by the PostgreSQL migrations on a fresh database.")
out.extend(SEED_SQL)

open(out_up, "w", encoding="utf-8", newline="\n").write("\n".join(out) + "\n")

down = ["SET FOREIGN_KEY_CHECKS = 0;"]
for tname in reversed(table_order):
    down.append(f"DROP TABLE IF EXISTS {bt(tname)};")
down.append("SET FOREIGN_KEY_CHECKS = 1;")
open(out_down, "w", encoding="utf-8", newline="\n").write("\n".join(down) + "\n")

print(f"tables={len(table_order)} indexes={len(indexes)} fks={len(fks)} warnings={len(warnings)}")
for w in warnings:
    print("  WARN:", w)
