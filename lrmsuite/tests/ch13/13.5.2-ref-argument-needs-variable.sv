// lrm: 13.5.2
// expect: error
// kind: semantic
module m;
  function automatic void f(ref int a); a = 1; endfunction
  initial f(5);
endmodule
