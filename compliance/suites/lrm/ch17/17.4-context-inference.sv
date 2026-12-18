// lrm: 17.4
// expect: pass
checker c (logic a, event e = $inferred_clock, logic rst = $inferred_disable);
  assert property (@e disable iff (rst) a);
endchecker
