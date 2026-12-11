// lrm: 12.5.2
// expect: pass
module m;
  int r;
  initial begin
    case (1)
      0: r = 0;
      1: r = 1;
    endcase
    case (1'b1)
      r > 3: r = 1;
      default: r = 0;
    endcase
  end
endmodule
