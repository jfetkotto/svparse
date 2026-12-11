// lrm: 35.7
// expect: error
// kind: semantic
module m;
  function int f(int a); return a; endfunction
  export "DPI-C" function f;
  export "DPI-C" function f;
endmodule
