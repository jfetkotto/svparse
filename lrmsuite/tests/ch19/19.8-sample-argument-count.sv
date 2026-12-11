// lrm: 19.8.1
// expect: error
// kind: semantic
module m (input logic a);
  covergroup cg with function sample (logic x); coverpoint x; endgroup
  cg c = new;
  initial c.sample();
endmodule
