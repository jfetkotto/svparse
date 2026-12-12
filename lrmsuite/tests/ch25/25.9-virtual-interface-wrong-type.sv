// lrm: 25.9
// expect: error
// kind: semantic
// error-line: 11
interface a; endinterface
interface b; endinterface
module top;
  a ai ();
  b bi ();
  virtual a v;
  initial v = bi;
endmodule
