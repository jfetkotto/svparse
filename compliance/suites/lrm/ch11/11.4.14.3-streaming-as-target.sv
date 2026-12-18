// lrm: 11.4.14.3
// expect: pass
module m;
  logic [7:0] a, b;
  logic [15:0] w;
  initial begin
    {>> {a, b}} = w;
    {<< 4 {a, b}} = w;
    {<< {w}} = 16'h1234;
  end
endmodule
