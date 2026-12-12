// lrm: 18.5.11
// expect: error
// kind: semantic
// error-line: 9
module m;
  class C;
    rand int a;
    function int f(output int o); o = 1; return 1; endfunction
    constraint c { a == f(a); }
  endclass
endmodule
