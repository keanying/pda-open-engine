/**
 * [INPUT]: PDT 登记请求和可选的市级来源字段。
 * [OUTPUT]: 以同一份定义创建门票、退款、分市目标与三层行政概念。
 * [POS]: SQLite 浏览器用例与 StarRocks 联调共用。每个实例独立决定首次登记和重复执行规则。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export async function seedMetrics(post,cityBindings=[]){
  const define=definition=>post('pdt/metrics',{revision:0,definition})
  await define({code:'paid',unit:'分',model:'ticket',field:'cents',aggregate:'SUM',dimensions:{site:'poi'}})
  await define({code:'buyers',unit:'人',model:'ticket',field:'buyer',aggregate:'COUNT_DISTINCT',dimensions:{site:'poi'}})
  await define({code:'refund',unit:'分',model:'returned',field:'cents',aggregate:'SUM',dimensions:{site:'scenic'}})
  await define({code:'net',formula:{left:'paid',right:'refund',op:'-',zeroMissing:true}})
  await define({code:'per',formula:{left:'net',right:'buyers',op:'/'}})
  await define({code:'goal',model:'target',field:'amount',unit:'分',aggregate:'SUM',dimensions:{city:'city'}})
  const concept=(code,name,bindings)=>post('pdt/metrics/concepts',{confirmed:true,revision:0,definition:{code,name,kind:'entity',space:name+'编码',meaning:'按'+name+'的标准编码归集门票和退款',bindings:bindings.map(b=>({space:name+'编码',...b}))}})
  await concept('scenic','景区',[{model:'ticket',field:'poi',space:'售票点',via:{model:'codes',from:'poi',to:'scenic'}},{model:'returned',field:'scenic'}])
  await concept('city','城市',[{model:'region',field:'city'},{model:'target',field:'city'},...cityBindings])
  await concept('province','省份',[{model:'region',field:'province'}])
}
