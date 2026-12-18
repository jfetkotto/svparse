// lrm: 13.3
// expect: pass
module m;
  function automatic void f(ref static var int x); endfunction
  function automatic void g(ref static bit a, var r); endfunction
  function automatic void h(const ref static var int x, var y); endfunction
  task automatic t(var int x, ref var int y); endtask
endmodule
