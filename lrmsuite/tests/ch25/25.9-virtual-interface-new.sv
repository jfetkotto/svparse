// lrm: 25.9
// expect: error
// kind: semantic
interface bus; endinterface
module top;
  virtual bus v;
  initial v = new;
endmodule
