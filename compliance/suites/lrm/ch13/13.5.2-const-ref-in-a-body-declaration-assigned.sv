// lrm: 13.5.2
// expect: error
// kind: semantic
// error-line: 9
module m;
  int v;
  function automatic void f;
    const ref int a;
    a = 1;
  endfunction
  initial f(v);
endmodule
