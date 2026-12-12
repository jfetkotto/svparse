// lrm: 18.17.3 18.17
// expect: pass
// case chooses a production by value.
module m;
  int n;
  initial begin
    randsequence (main)
      main : case (n) 0: one; default: two; endcase;
      one : { n = 1; };
      two : { n = 2; };
    endsequence
    if (n != 1) $error("n is %0d", n);
  end
endmodule
