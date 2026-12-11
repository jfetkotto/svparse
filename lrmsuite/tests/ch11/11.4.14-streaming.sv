// lrm: 11.4.14 11.4.14.1 11.4.14.2
// expect: pass
module m;
  logic [7:0] a, b;
  logic [15:0] w;
  initial begin
    w = {>> {a, b}};
    w = {<< {a, b}};
    w = {<< 4 {a, b}};
    w = {<< byte {a, b}};
    w = {>> 8 {a, b}};
  end
endmodule
