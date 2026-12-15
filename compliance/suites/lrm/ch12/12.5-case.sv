// lrm: 12.5
// expect: pass
module m;
  logic [1:0] s;
  int r;
  initial begin
    case (s)
      2'b00: r = 0;
      2'b01, 2'b10: r = 1;
      default: r = 2;
    endcase
    case (s) default: ; endcase
    case (s)
      0: ;
      1: begin r = 1; end
    endcase
    case (r)
      0: r = 1;
      default r = 2;
    endcase
  end
endmodule
