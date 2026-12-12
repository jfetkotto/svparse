// lrm: 25.9
// expect: error
// kind: semantic
// error-line: 8
interface bus; endinterface
module top;
  virtual bus v;
  initial v = new;
endmodule
