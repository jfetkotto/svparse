// lrm: 6.21
// expect: error
// kind: semantic
// error-line: 7
module m;
  function automatic void f(ref bit a, r);
    static bit l = r;
  endfunction
endmodule
