// lrm: 10.3.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  logic [3:0] v;
  assign v[2:0] = 3'b001;
  assign v[3:1] = 3'b010;
endmodule
