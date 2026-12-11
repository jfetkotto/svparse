// lrm: 25.9
// expect: error
// kind: semantic
interface bus; logic d; modport m (input d); endinterface
module top;
  virtual bus v;
  virtual bus.m vm;
  initial v = vm;
endmodule
