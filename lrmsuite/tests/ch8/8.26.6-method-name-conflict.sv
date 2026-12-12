// lrm: 8.26.6.1
// expect: error
// kind: semantic
// error-line: 10 11
// Two interface classes declare f with different signatures; the class
// must resolve it with one that is compatible with both.
module m;
  interface class A; pure virtual function int f(); endclass
  interface class B; pure virtual function string f(); endclass
  class C implements A, B;
    virtual function int f(); return 0; endfunction
  endclass
endmodule
