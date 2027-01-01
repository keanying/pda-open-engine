/**
 * [INPUT]: 服务端普通 API 目录、环境前缀与未配置分析库的个人记录。
 * [OUTPUT]: 按 API ID 生成编辑行和线上行。为 PDA 与 PDT 提供同一份可见资产。
 * [POS]: 此处只投影数据。endpoints.js 负责加载与操作，避免目录反向引用编辑器。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {reactive,computed} from 'vue'
import {list} from './ledger.js'
import {identity} from './identity.js'

export const empty=()=>({loaded:false,loading:false,engine:'',prefix:'',editable:false,items:[],models:{},hasKey:false,error:''})
export const directory=reactive(empty())

function asRow(item,published){
 const spec=published?item.published:item.draft
 return {
  id:item.apiId,endpoint:item,published,spec,
  values:[spec.name,directory.prefix+spec.path,spec.method,
   published?'v'+item.version:item.online?'v'+item.version+' · 有草稿':'待发布',
   published?(item.online?'已发布':'已下线'):'草稿',item.owner]
 }
}

export const endpointRows=computed(()=>{
 if(!directory.loaded)return []
 if(!directory.engine)return list('endpoints')
 return directory.items.map(item=>asRow(item,!item.draft))
})
export const onlineRows=computed(()=>directory.engine?
 directory.items.filter(item=>item.online).map(item=>asRow(item,true)):
 endpointRows.value.filter(r=>r.values[4]==='已发布'))

// 无服务身份的离线调用沿用个人记录。服务端加载失败时，禁止混入旧目录。
export function endpointAssets(){
 if(!identity.mode&&!directory.loaded)return list('endpoints')
 if(directory.error)return []
 return endpointRows.value
}
export const endpointKeyForId=id=>'api:'+id
export const directoryKey=row=>row.endpoint?endpointKeyForId(row.id):row.values[0]
