import type { CoreFiles, KnowledgePayload, KnowledgeResult, SectorProfile } from '../types'
import { LEADER_MAP, SECTOR_KB } from './sector-kb'
import { NAME_MAP } from './name-map'
import { ASOF, MARKET_CONTEXT, STOCK_KB } from './stock-kb'

export { ASOF, DISCLAIMER, MARKET_CONTEXT, STOCK_KB } from './stock-kb'
export { HK_NAME_MAP, NAME_MAP } from './name-map'
export { LEADER_MAP, SECTOR_KB } from './sector-kb'

export const KNOWLEDGE_PATH = 'stock_diagnose/assets/knowledge.json'

export function sectorProfile(industry: string): SectorProfile {
  if (Object.hasOwn(SECTOR_KB, industry)) return SECTOR_KB[industry]
  for (const [key, value] of Object.entries(SECTOR_KB)) {
    if (key && (industry.includes(key) || key.includes(industry))) return value
  }
  return {
    position: '（未收录，按通用口径）', profit: '中', imagination: '中',
    stability: '中', rigid: false, feature: '跟随所属板块 beta',
  }
}

export function knowledgePayload(): KnowledgePayload {
  return {
    asof: ASOF,
    stock_kb: STOCK_KB,
    sector_kb: SECTOR_KB,
    name_map: NAME_MAP,
    market_context: MARKET_CONTEXT,
    leader_map: LEADER_MAP,
  }
}

export async function readKnowledge(files?: CoreFiles): Promise<KnowledgeResult> {
  const bytes = await files?.readBytes(KNOWLEDGE_PATH)
  return bytes ? { kind: 'file', bytes } : { kind: 'generated', payload: knowledgePayload() }
}
