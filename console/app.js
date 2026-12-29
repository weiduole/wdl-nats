// 静态演示界面脚本：仅切换视图与绘制示例曲线，不发起任何网络请求。
(function () {
  var tabs = document.querySelectorAll('.tab');
  var panels = document.querySelectorAll('.view-panel');

  tabs.forEach(function (btn) {
    btn.addEventListener('click', function () {
      var target = 'view-' + btn.getAttribute('data-view');
      tabs.forEach(function (t) { t.classList.remove('active'); });
      panels.forEach(function (p) { p.classList.toggle('hidden', p.id !== target); });
      btn.classList.add('active');
    });
  });

  var themeBtn = document.getElementById('themeBtn');
  themeBtn.addEventListener('click', function () {
    var root = document.documentElement;
    var dark = root.getAttribute('data-theme') === 'dark';
    root.setAttribute('data-theme', dark ? 'light' : 'dark');
    themeBtn.textContent = dark ? '深色' : '浅色';
  });

  var samples = [38, 42, 40, 46, 52, 48, 44, 50, 56, 60, 54, 58, 62, 55, 49, 53, 61, 64, 59, 52, 57, 63, 60, 66];
  var points = samples.map(function (v, i) {
    var x = Math.round((i / (samples.length - 1)) * 720);
    var y = Math.round(140 - v * 1.6);
    return x + ',' + y;
  });
  document.getElementById('trendLine').setAttribute('points', points.join(' '));
  document.getElementById('trendArea').setAttribute('points', '0,160 ' + points.join(' ') + ' 720,160');
})();
