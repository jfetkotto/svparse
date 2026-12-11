// lrm: 25.9
// expect: pass
interface bus; logic d; modport m (input d); endinterface
module top;
  bus b ();
  virtual bus v;
  virtual bus.m vm;
  initial begin vm = b; vm = v; end
endmodule
