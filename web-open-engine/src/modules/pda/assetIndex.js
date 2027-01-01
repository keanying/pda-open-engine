/**
 * [INPUT]: 当前会话权限、PDT 授权模型与标签、PDD 可见接口和离线记录。
 * [OUTPUT]: 为 PDA 提供同一份资产行。按编码追踪多来源标签，复用 PDT 的业务域树。
 * [POS]: 仅在当前页面读取。联机目录空或读取失败时不引入旧模型与标签。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
import {computed,onMounted,onUnmounted,reactive,shallowRef} from 'vue'
import {metricRequest} from '../../api/metrics.js'
import {can,canModule,identity,isShared} from '../../store/identity.js'
import {source} from '../../store/catalog.js'
import {mock} from '../../mock/mock.js'
import {domainTree} from '../../mock/catalog.js'
import {groupDomains,lineage,mergeDomainTree,modelStatus} from '../pdt/pdtAssets.js'

export function projectAssets(book,physical,user=identity.user){
  // 复核清单只在 PDT 开放。组合标签按全部依赖归域，每项只生成一行。
  const tags=lineage({...book,reviewMetrics:[]},physical)
  const byCode=new Map(physical.map(m=>[m.code,m]))
  function row(type,item,sources,description){
    const own=!!user?.id && item.owner===user.id
    const domains=new Set(sources.map(code=>byCode.get(code)?.domain).filter(Boolean))
    return {
      type,code:item.code,name:item.name||item.code,live:item,sources,description,
      level:item.level||item.body?.level||'—',domain:[...domains].join('、')||'未划分',
      own,owner:own?user.name:item.owner||'',shared:isShared(item,user),
      access:item.issue||item.status==='missing'?'需复核':'可直接使用'
    }
  }
  const rows=[
    ...physical.map(m=>row('模型',m,[m.code],modelStatus[m.status])),
    ...tags.map(t=>row('标签',t,t.sources,t.expression))
  ]
  return {rows,tags,physical,groups:groupDomains(physical)}
}

export function useAssets(ui,load=true){
  const live=source.starrocks
  const enabled=live && load && canModule('PDA') && canModule('PDT') && can('query')
  const data=shallowRef({rows:[],tags:[],physical:[],groups:[]})
  const items=computed(()=>{
    if(!canModule('PDA'))return []
    if(!live)return mock.search('','全部','',ui.records)
    const apis=canModule('PDD')?mock.search('','API','',ui.records):[]
    return [...data.value.rows,...apis]
  })
  const tree=computed(()=>mergeDomainTree(domainTree(),data.value.groups))
  const state=reactive({live,items,data,tree,loading:enabled,error:'',refresh})
  let sequence=0
  async function refresh(){
    if(!enabled)return
    const ticket=++sequence
    state.loading=true
    state.error=''
    try{
      const [book,{models}]=await Promise.all([metricRequest('pdt'),metricRequest('pdt','/models')])
      if(ticket===sequence)data.value=projectAssets(book,models)
    }catch(e){
      if(ticket!==sequence)return
      data.value=projectAssets({metrics:[]},[])
      state.error=e.message
    }finally{
      if(ticket===sequence)state.loading=false
    }
  }
  if(enabled){
    onMounted(refresh)
    onUnmounted(()=>sequence++)
  }
  return state
}
