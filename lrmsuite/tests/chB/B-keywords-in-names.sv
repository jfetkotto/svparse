// lrm: B
// expect: pass
// A longer name that starts with a keyword is an ordinary identifier.
module m;
  int module_x, wire1, logic_v, always_x, bit_, _if, end1, class2, ifx;
endmodule
