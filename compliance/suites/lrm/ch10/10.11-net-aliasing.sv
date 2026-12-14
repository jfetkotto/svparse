// lrm: 10.11
// expect: pass
module m;
  wire a, b, c;
  wire [3:0] x, y;
  alias a = b = c;
  alias x = y;
  alias {a, b} = x[1:0];
endmodule
