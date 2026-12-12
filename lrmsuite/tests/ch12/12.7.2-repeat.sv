// lrm: 12.7.2
// expect: pass
module m;
  int n;
  initial begin
    repeat (3) n++;
    repeat (n) begin n--; end
    repeat (2 + 1) ;
  end
endmodule
