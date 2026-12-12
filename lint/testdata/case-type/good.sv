typedef enum logic [1:0] { A, B } ab_t;
module top (input ab_t e, input logic [1:0] s, input logic [3:0] n, input logic [7:0] v, output logic o);
  always_comb begin
    o = 1'b0;
    case (e)
      A, B: o = 1'b1;                  // the enum's own members
      default: o = 1'b0;
    endcase
    case (s)
      2'b01: o = 1'b1;                 // same type
      3: o = 1'b1;                     // a constant that fits
      '1: o = 1'b0;
      default: o = 1'b0;
    endcase
    casez (v)
      8'b1???_????: o = 1'b1;
      default: o = 1'b0;
    endcase
    case (s) inside
      [0:1]: o = 1'b1;
      default: o = 1'b0;
    endcase
  end
endmodule

module ins (input ab_t e, input logic [1:0] s, output logic o1, o2);
  logic [1:0] arr [2];
  assign o1 = e inside {A, B};
  assign o2 = s inside {[0:2], [1:$], arr};
endmodule
