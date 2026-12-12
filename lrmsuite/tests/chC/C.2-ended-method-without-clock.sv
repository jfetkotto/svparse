// lrm: C.2.3
// expect: pass
// "ended" was the Verilog-style form of triggered, removed from the language
// (kept here only as an ordinary method name that must not parse as a keyword).
module m;
  class C; function int ended(); return 0; endfunction endclass
  C c; int n;
  initial n = c.ended();
endmodule
