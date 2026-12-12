// lrm: 8.20
// expect: error
// kind: semantic
// error-line: 7
module m;
  class A; virtual function int f(); return 0; endfunction endclass
  class B extends A; virtual function string f(); return ""; endfunction endclass
endmodule
