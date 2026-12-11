// lrm: 10.4.2 13.4
// expect: pass
// A nonblocking assignment is legal in a function (it takes no time).
module m;
  logic q;
  function void f(logic d); q <= d; endfunction
endmodule
