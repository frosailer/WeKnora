/**
 * 本部署不提供的解析引擎（云服务）：`MinerU Cloud`、`PaddleOCR-VL Cloud`、
 * `智源云`（`weknoracloud`，实际指向腾讯云服务）。
 *
 * 只隐藏 UI 入口，后端解析能力与已有知识库配置保持不变。过滤点集中在
 * `stores/editorResources.ts`（共享的 `parserEngines`），设置页因为直接调用
 * 接口，也复用这个判断。
 */
const HIDDEN_PARSER_ENGINES = new Set(['weknoracloud', 'mineru_cloud', 'paddleocr_vl_cloud'])

export function isHiddenParserEngine(name?: string | null): boolean {
  return !!name && HIDDEN_PARSER_ENGINES.has(name)
}

export function filterVisibleParserEngines<T extends { Name: string }>(engines: T[]): T[] {
  return engines.filter(engine => !isHiddenParserEngine(engine.Name))
}
