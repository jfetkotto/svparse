// lrm: 16.12.16
// expect: pass
module m (input logic clk, input logic [1:0] s, input logic a, b);
  property p;
    case (s)
      2'b00: a;
      2'b01, 2'b10: b;
      default: a ##1 b;
    endcase
  endproperty
endmodule
