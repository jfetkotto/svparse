// lrm: 17.8
// expect: pass
checker c (logic a);
  function automatic logic inv(logic x); return !x; endfunction
  function void f(); endfunction
  assert property (@(posedge a) inv(a));
endchecker
