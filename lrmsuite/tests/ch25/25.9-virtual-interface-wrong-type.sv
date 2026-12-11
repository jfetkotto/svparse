// lrm: 25.9
// expect: error
// kind: semantic
interface a; endinterface
interface b; endinterface
module top;
  a ai ();
  b bi ();
  virtual a v;
  initial v = bi;
endmodule
