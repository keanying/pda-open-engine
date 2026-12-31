/**
 * [INPUT]: 可见物理模型、授权字段、已登记指标和当前概念草稿。
 * [OUTPUT]: 给出附理由的候选项，校验人工选择的同码或异码映射。
 * [POS]: PDT 只提交人工勾选的映射。PDQ 和 PDD 只消费已确认版本。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const kinds={entity:'实体',time:'时间',category:'分类'}
const normalize=k=>String(k||'').toLowerCase().replaceAll('_','')
export function candidates(modelFields,assets,draft){
  const selected=new Set(draft.bindings.flatMap(b=>[b.model,b.mode==='map'?b.via?.model:null]))
  const anchors=new Set([draft.code,...draft.bindings.map(b=>b.field)].filter(Boolean).map(normalize))
  const aliasMatches=new Set()
  for(const {body:d} of assets){
    if(!d.dimensions)continue
    for(const [alias,field] of Object.entries(d.dimensions)){
      if(anchors.has(normalize(alias)))aliasMatches.add(d.model+'.'+field)
    }
  }
  const out=[]
  for(const [model,fields] of Object.entries(modelFields)){
    if(selected.has(model))continue
    for(const field of fields){
      const reason=aliasMatches.has(model+'.'+field)?'指标维度名相同':anchors.has(normalize(field))?'字段名相似':''
      if(reason)out.push({model,field,reason})
    }
  }
  return out
}

export function conceptBody(draft){
  const {name,code,space,meaning,kind}=draft
  if(!name||!space||!meaning||!/^[A-Za-z_]\w{0,127}$/.test(code))throw Error('请填写名称、有效编码、标准编码体系和业务含义')
  if(!draft.bindings.length)throw Error('请添加并确认来源字段')
  const models=new Set()
  const bindings=draft.bindings.map(b=>{
    if(models.has(b.model))throw Error('同一模型只能为本概念提供一个字段')
    models.add(b.model)
    if(!b.field||!b.model)throw Error('请选择来源模型和字段')
    if(!b.mode)throw Error('请逐项确认来源与标准编码的关系')
    const binding={model:b.model,field:b.field,space}
    if(b.mode==='map'){
      if(!b.space||b.space===space)throw Error('请填写不同于标准的来源编码体系')
      if(!b.via?.model||!b.via.from||!b.via.to||b.via.from===b.via.to)throw Error('请选择对照表、来源码和标准码字段')
      binding.space=b.space
      binding.via={...b.via}
    }
    return binding
  })
  return {name,code,space,meaning,kind,bindings}
}

export function conceptDraft(asset){
  const d=asset?.body||{code:'',name:'',kind:'entity',space:'',meaning:'',bindings:[]}
  return {...d,bindings:d.bindings.map(b=>({...b,mode:b.via?'map':'direct',via:{...b.via}}))}
}

export function relevantConcepts(leaves,assets){
  if(!leaves.length)return []
  return assets.filter(item=>!item.body.disabled && leaves.every(leaf=>
    item.body.bindings.some(b=>b.model===leaf.model && Object.values(leaf.dimensions||{}).includes(b.field))))
}
