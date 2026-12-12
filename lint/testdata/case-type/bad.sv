typedef enum logic [1:0] { A, B } ab_t;
typedef enum logic [1:0] { C, D } cd_t;
module top #(parameter W = "inv") (input ab_t e, input logic [1:0] s, input logic [7:0] wide, input int i, output logic o);
  always_comb begin
    o = 1'b0;
    case (e)
      C: o = 1'b1;                     // want
      default: o = 1'b0;
    endcase
    case (s)
      wide: o = 1'b1;                  // want
      default: o = 1'b0;
    endcase
    case (s)
      i: o = 1'b1;                     // want
      default: o = 1'b0;
    endcase
    case (s)
      W: o = 1'b1;                     // want
      default: o = 1'b0;
    endcase
  end
endmodule

module wrap (input ab_t e, input logic [1:0] s, input logic [7:0] wide, input int i, output logic o);
  top #(.W(-1)) u (.*);
endmodule

module ins (input ab_t e, input logic [1:0] s, input logic [7:0] wide, output logic o1, o2, o3);
  assign o1 = e inside {A, C};         // want
  assign o2 = s inside {[0:wide]};     // want
  always_comb begin
    case (s) inside
      [wide:3]: o3 = 1'b1;             // want
      default: o3 = 1'b0;
    endcase
  end
endmodule
