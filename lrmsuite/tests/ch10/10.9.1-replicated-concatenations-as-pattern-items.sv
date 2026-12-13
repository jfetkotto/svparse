// lrm: 10.9.1
// expect: pass
module m;
  bit [3:0] b [2] = '{{4{1'b1}}, {4{1'b0}}};
  bit [3:0] c [2] = '{4'd0, {2{2'b01}}};
  bit [3:0] d [2] = '{2{{4{1'b1}}}};
endmodule
