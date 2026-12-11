// lrm: 13.5.3
// expect: error
// kind: semantic
module m;
  function int f(int a = "x y z w v"); return a; endfunction
  function int g(string a = 5); return 0; endfunction
endmodule
