// lrm: 6.20.1 11.3.5 8.25
// expect: error
// kind: semantic
// error-line: 10, 13, 16
// Each value needs that of the next specialization, whatever i is: these
// operands are always evaluated.
module m;
  class C #(int i = 0);
    localparam bit [7 : 0] P = 3;
    localparam int R = int'(C#(i + 1)::R);
  endclass
  class D #(int i = 0);
    localparam bit [7 : 0] R = {2{D#(i + 1)::R[3 : 0]}};
  endclass
  class E #(int i = 0);
    localparam int R = $clog2(E#(i + 1)::R);
  endclass
  logic [C#(2)::P : 0] x;
endmodule
