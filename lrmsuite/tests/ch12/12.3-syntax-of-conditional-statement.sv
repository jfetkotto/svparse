// lrm: 12.3
// expect: pass
module m;
  int a, b;
  initial begin
    if (a) b = 1;
    else if (b) b = 2;
    else b = 3;
    case (a) 1: b = 1; default: b = 0; endcase
  end
endmodule
