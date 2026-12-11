// lrm: 10.4 11.4.2
// expect: error
// kind: semantic
module m;
  wire [3:0] w;
  initial w++;
endmodule
