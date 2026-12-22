/**
 * [INPUT]: 设计稿的演示序列和绘图回调。
 * [OUTPUT]: charts 按路由提供图表数据和布局。
 * [POS]: 由工作区按需加载。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export const charts={
overview(plot){
    var font = { family: 'Inter, "Noto Sans SC", sans-serif', size: 11, color: '#64748B' };
    var config = { responsive: true, displayModeBar: false, displaylogo: false };
    var days = [];
    for (var i = 19; i <= 31; i++) days.push('05-' + i);
    for (var j = 1; j <= 17; j++) days.push('06-' + (j < 10 ? '0' + j : j));
    days = days.slice(-30);


      var active = [2310,2402,2380,1620,1580,2450,2512,2533,2498,2470,1710,1650,2560,2610,2644,2601,2588,1802,1745,2672,2701,2735,2710,2690,1850,1790,2780,2805,2846,2820];
      var query = [1120,1168,1150,760,742,1190,1226,1240,1218,1205,820,795,1250,1278,1296,1270,1262,880,846,1310,1330,1352,1338,1325,905,870,1380,1395,1412,1401];
      plot('chart-active', [
        { type: 'scatter', mode: 'lines', name: '活跃用户', x: days, y: active, line: { color: '#5D5FEF', width: 3, shape: 'spline' }, fill: 'tozeroy', fillcolor: 'rgba(93,95,239,0.08)', hovertemplate: '%{x}<br>活跃用户 %{y:,}<extra></extra>' },
        { type: 'scatter', mode: 'lines', name: '查询人数', x: days, y: query, line: { color: '#5BD3E0', width: 3, shape: 'spline' }, hovertemplate: '%{x}<br>查询人数 %{y:,}<extra></extra>' }
      ], {
        margin: { t: 10, r: 10, b: 30, l: 44 }, paper_bgcolor: '#FFFFFF', plot_bgcolor: '#FFFFFF', font: font, showlegend: false,
        xaxis: { type: 'category', showgrid: false, tickangle: 0, nticks: 8, linecolor: '#E2E8F0' },
        yaxis: { gridcolor: '#F1F5F9', zeroline: false, tickformat: ',' },
        hovermode: 'x unified'
      }, config);



      plot('chart-usage', [{
        type: 'bar', orientation: 'h',
        y: ['供应链', '商品', '会员', '销售'], x: [52.4, 66.8, 74.1, 83.6],
        marker: { color: ['#C4C6FB', '#5BD3E0', '#5A8DF0', '#5D5FEF'] },
        text: ['52.4%', '66.8%', '74.1%', '83.6%'], textposition: 'outside', cliponaxis: false,
        hovertemplate: '%{y}业务域 %{x:.1f}%<extra></extra>'
      }], {
        margin: { t: 10, r: 44, b: 30, l: 56 }, paper_bgcolor: '#FFFFFF', plot_bgcolor: '#FFFFFF', font: font, showlegend: false, bargap: 0.45,
        xaxis: { range: [0, 100], gridcolor: '#F1F5F9', ticksuffix: '%', zeroline: false },
        yaxis: { showgrid: false }
      }, config);



      var api = [2.0,2.1,2.1,1.4,1.3,2.2,2.3,2.3,2.2,2.2,1.5,1.4,2.3,2.4,2.4,2.4,2.3,1.6,1.5,2.4,2.5,2.5,2.5,2.4,1.7,1.6,2.5,2.6,2.6,2.41];
      plot('chart-api', [{
        type: 'bar', x: days, y: api,
        marker: { color: api.map(function (v, k) { return k === api.length - 1 ? '#EF4F7E' : '#5D5FEF'; }), opacity: 0.9 },
        hovertemplate: '%{x}<br>%{y:.2f}M 次<extra></extra>'
      }], {
        margin: { t: 10, r: 10, b: 30, l: 34 }, paper_bgcolor: '#FFFFFF', plot_bgcolor: '#FFFFFF', font: font, showlegend: false, bargap: 0.35,
        xaxis: { type: 'category', showgrid: false, tickangle: 0, nticks: 5, linecolor: '#E2E8F0' },
        yaxis: { gridcolor: '#F1F5F9', zeroline: false, ticksuffix: 'M' }
      }, config);

  },
preview(plot){
  var font = { family: 'Inter, "Noto Sans SC", sans-serif', size: 11, color: '#64748B' };
  var cfg = { responsive: true, displayModeBar: false, displaylogo: false };
  var d = []; for (var i = 19; i <= 31; i++) d.push('05-' + i); for (var j = 1; j <= 17; j++) d.push('06-' + (j < 10 ? '0' + j : j));
  var v3 = [580,602,596,420,410,612,628,634,620,618,446,432,640,652,660,650,646,470,458,668,676,684,678,672,486,470,690,702,712,706];
  var v4 = v3.map(function (x) { return Math.round(x * 0.974); });

    plot('chart-trend', [
      { type: 'scatter', mode: 'lines', x: d, y: v3, line: { color: '#5D5FEF', width: 3, shape: 'spline' }, fill: 'tozeroy', fillcolor: 'rgba(93,95,239,0.07)', name: 'v3', hovertemplate: '%{x} v3 %{y} 万<extra></extra>' },
      { type: 'scatter', mode: 'lines', x: d, y: v4, line: { color: '#EF4F7E', width: 2, dash: 'dot', shape: 'spline' }, name: 'v4', hovertemplate: '%{x} v4 %{y} 万<extra></extra>' }
    ], { margin: { t: 10, r: 10, b: 30, l: 40 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: font, showlegend: false, xaxis: { type: 'category', nticks: 8, showgrid: false, linecolor: '#E2E8F0' }, yaxis: { gridcolor: '#F1F5F9', zeroline: false } }, cfg);


    plot('chart-dist', [{ type: 'bar', orientation: 'h', y: ['合肥', '苏州', '南京', '杭州', '上海'], x: [1820, 2610, 2950, 4210, 6880], marker: { color: ['#C4C6FB', '#C4C6FB', '#5BD3E0', '#5A8DF0', '#5D5FEF'] }, hovertemplate: '%{y} %{x} 万<extra></extra>' }],
      { margin: { t: 10, r: 10, b: 30, l: 40 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: font, bargap: 0.4, xaxis: { gridcolor: '#F1F5F9', zeroline: false }, yaxis: { showgrid: false } }, cfg);

},
aggregate(plot){

    var c = ['上海', '杭州', '南京', '苏州', '合肥'];
    plot('chart-agg', [
      { type: 'bar', name: '订单量', x: c, y: [186420, 114233, 80914, 71507, 42118], marker: { color: '#5D5FEF' }, hovertemplate: '%{x} 订单量 %{y:,}<extra></extra>' },
      { type: 'bar', name: '支付人数', x: c, y: [121904, 76018, 55320, 48661, 29870], marker: { color: '#5BD3E0' }, hovertemplate: '%{x} 支付人数 %{y:,}<extra></extra>' }
    ], { barmode: 'group', bargap: 0.35, bargroupgap: 0.1, margin: { t: 10, r: 10, b: 30, l: 56 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: { family: 'Inter, "Noto Sans SC"', size: 11, color: '#64748B' }, showlegend: false, xaxis: { showgrid: false }, yaxis: { gridcolor: '#F1F5F9', zeroline: false, tickformat: ',' } }, { responsive: true, displayModeBar: false, displaylogo: false });

},
results(plot){

    var d = ['06-04','06-05','06-06','06-07','06-08','06-09','06-10','06-11','06-12','06-13','06-14','06-15','06-16','06-17'];
    var a = [2280,2310,1620,1580,2350,2390,2402,2376,2410,1702,1660,2402,2388,2416];
    var b = [1830,1860,1310,1270,1890,1920,1931,1912,1946,1380,1342,1958,1970,1982];
    var c = [1590,1620,1150,1120,1650,1680,1692,1671,1700,1210,1180,1702,1720,1745];
    var base = { type: 'scatter', mode: 'lines+markers', x: d };
    plot('chart-res', [
      Object.assign({}, base, { y: a, name: '南京西路旗舰店', line: { color: '#5D5FEF', width: 3, shape: 'spline' }, marker: { size: 5 } }),
      Object.assign({}, base, { y: b, name: '湖滨银泰店', line: { color: '#5BD3E0', width: 3, shape: 'spline' }, marker: { size: 5 } }),
      Object.assign({}, base, { y: c, name: '新街口店', line: { color: '#EF4F7E', width: 3, shape: 'spline' }, marker: { size: 5 } })
    ], { margin: { t: 10, r: 10, b: 30, l: 44 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: { family: 'Inter, "Noto Sans SC"', size: 11, color: '#64748B' }, showlegend: false, hovermode: 'x unified', xaxis: { type: 'category', showgrid: false, linecolor: '#E2E8F0' }, yaxis: { gridcolor: '#F1F5F9', zeroline: false, tickformat: ',' } }, { responsive: true, displayModeBar: false, displaylogo: false });

},
monitoring(plot){
  var font = { family: 'Inter, "Noto Sans SC"', size: 11, color: '#64748B' };
  var cfg = { responsive: true, displayModeBar: false, displaylogo: false };
  var h = []; for (var i = 0; i < 24; i++) h.push((i < 10 ? '0' : '') + i + ':00');
  var calls = [32,21,15,12,10,14,38,92,168,182,176,160,142,150,158,149,140,132,118,96,84,70,56,42];
  var sr = [99.98,99.99,99.99,99.99,99.98,99.97,99.95,99.70,99.82,99.88,99.91,99.93,99.94,99.95,99.94,99.93,99.95,99.96,99.96,99.97,99.97,99.98,99.98,99.98];
  var p50 = [62,60,58,57,58,60,74,180,150,128,110,96,90,92,94,95,92,88,84,80,76,72,68,64];
  var p95 = [180,170,168,166,170,176,240,860,720,610,520,430,400,410,420,415,405,390,360,330,300,260,230,200];

    plot('chart-calls', [
      { type: 'bar', x: h, y: calls, marker: { color: '#5D5FEF', opacity: 0.85 }, name: '调用量', hovertemplate: '%{x} %{y}K 次<extra></extra>' },
      { type: 'scatter', mode: 'lines', x: h, y: sr, yaxis: 'y2', line: { color: '#10B981', width: 2.5, shape: 'spline' }, name: '成功率', hovertemplate: '%{x} 成功率 %{y}%<extra></extra>' }
    ], { margin: { t: 10, r: 44, b: 30, l: 40 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: font, showlegend: false, bargap: 0.3, xaxis: { type: 'category', nticks: 8, showgrid: false, linecolor: '#E2E8F0' }, yaxis: { gridcolor: '#F1F5F9', zeroline: false, ticksuffix: 'K' }, yaxis2: { overlaying: 'y', side: 'right', range: [99.5, 100], showgrid: false, ticksuffix: '%' } }, cfg);


    plot('chart-latency', [
      { type: 'scatter', mode: 'lines', x: h, y: p50, line: { color: '#5BD3E0', width: 3, shape: 'spline' }, name: 'P50', hovertemplate: '%{x} P50 %{y}ms<extra></extra>' },
      { type: 'scatter', mode: 'lines', x: h, y: p95, line: { color: '#EF4F7E', width: 3, shape: 'spline' }, fill: 'tonexty', fillcolor: 'rgba(239,79,126,0.06)', name: 'P95', hovertemplate: '%{x} P95 %{y}ms<extra></extra>' },
      { type: 'scatter', mode: 'lines', x: h, y: h.map(function () { return 500; }), line: { color: '#94A3B8', width: 1, dash: 'dash' }, hoverinfo: 'skip', name: '阈值' }
    ], { margin: { t: 10, r: 10, b: 30, l: 44 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: font, showlegend: false, xaxis: { type: 'category', nticks: 8, showgrid: false, linecolor: '#E2E8F0' }, yaxis: { gridcolor: '#F1F5F9', zeroline: false, ticksuffix: 'ms' } }, cfg);

},
alerts(plot){

    var d = ['06-12', '06-13', '06-14', '06-15', '06-16', '06-17', '06-18'];
    var base = { type: 'bar', x: d };
    plot('chart-alerts', [
      Object.assign({}, base, { name: '异常访问', y: [2, 1, 3, 1, 2, 2, 1], marker: { color: '#5D5FEF' } }),
      Object.assign({}, base, { name: '大批量导出', y: [1, 0, 1, 2, 0, 1, 1], marker: { color: '#EF4F7E' } }),
      Object.assign({}, base, { name: '高频调用', y: [3, 2, 1, 2, 4, 1, 2], marker: { color: '#5BD3E0' } })
    ], { barmode: 'stack', bargap: 0.5, margin: { t: 10, r: 10, b: 30, l: 30 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: { family: 'Inter, "Noto Sans SC"', size: 11, color: '#64748B' }, showlegend: false, xaxis: { type: 'category', showgrid: false, linecolor: '#E2E8F0' }, yaxis: { gridcolor: '#F1F5F9', zeroline: false, dtick: 2 } }, { responsive: true, displayModeBar: false, displaylogo: false });

},
quality(plot){

    var d = []; for (var i = 19; i <= 31; i++) d.push('05-' + i); for (var j = 1; j <= 17; j++) d.push('06-' + (j < 10 ? '0' + j : j));
    var y = [2.1,3.8,-1.0,-29.5,-2.4,49.3,2.6,1.0,-2.2,-0.3,-27.8,-3.1,48.1,1.9,1.2,-1.5,-0.6,-27.3,-2.6,45.9,1.2,1.2,-0.9,-0.9,-27.7,-3.3,46.8,1.7,1.4,18.4];
    var wk = y.map(function (v, k) { return k; });
    var norm = [2.1,3.8,-1.0,1.4,-2.4,2.3,2.6,1.0,-2.2,-0.3,0.8,-3.1,2.1,1.9,1.2,-1.5,-0.6,1.3,-2.6,2.9,1.2,1.2,-0.9,-0.9,1.7,-3.3,2.8,1.7,1.4,18.4];
    plot('chart-fluct', [
      { type: 'scatter', mode: 'lines', x: d, y: d.map(function () { return 15; }), line: { color: 'rgba(239,79,126,0)', width: 0 }, hoverinfo: 'skip', showlegend: false },
      { type: 'scatter', mode: 'lines', x: d, y: d.map(function () { return -15; }), fill: 'tonexty', fillcolor: 'rgba(91,211,224,0.12)', line: { color: 'rgba(0,0,0,0)', width: 0 }, hoverinfo: 'skip', showlegend: false },
      { type: 'scatter', mode: 'lines+markers', x: d, y: norm, line: { color: '#5D5FEF', width: 2.5, shape: 'spline' }, marker: { size: norm.map(function (v) { return Math.abs(v) > 15 ? 11 : 5; }), color: norm.map(function (v) { return Math.abs(v) > 15 ? '#EF4F7E' : '#5D5FEF'; }) }, hovertemplate: '%{x} 环比 %{y}%<extra></extra>' }
    ], { margin: { t: 10, r: 10, b: 30, l: 40 }, paper_bgcolor: '#fff', plot_bgcolor: '#fff', font: { family: 'Inter, "Noto Sans SC"', size: 11, color: '#64748B' }, showlegend: false, xaxis: { type: 'category', nticks: 8, showgrid: false, linecolor: '#E2E8F0' }, yaxis: { gridcolor: '#F1F5F9', zeroline: true, zerolinecolor: '#E2E8F0', ticksuffix: '%', range: [-22, 24] } }, { responsive: true, displayModeBar: false, displaylogo: false });

}
}
