// lrm: 12.5.4
// expect: pass
module m;
  int a, r;
  initial begin
    case (a) inside
      1, 2: r = 1;
      [3:5]: r = 2;
      [$:0]: r = 3;
      default: r = 4;
    endcase
  end
endmodule
