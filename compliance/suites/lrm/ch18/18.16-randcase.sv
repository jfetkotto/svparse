// lrm: 18.16
// expect: pass
module m;
  int a, w;
  initial begin
    randcase
      1: a = 1;
      2: a = 2;
      w + 1: a = 3;
      3: begin a = 4; end
    endcase
  end
endmodule
