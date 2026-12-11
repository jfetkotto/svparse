// lrm: 6.8
// expect: pass
module m;
  int a;
  int b = 5, c, d = 7;
  var e;
  var logic [3:0] f = 4'hf;
  var byte g;
  logic signed [7:0] h;
  static int s = 1;
  localparam int B = 5;
  if (B != 5) $error("b");
endmodule
