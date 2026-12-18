// lrm: 11.4.11 12.6.3
// expect: pass
module m;
  typedef union tagged { void Invalid; int Valid; } v_t;
  v_t v;
  int r;
  initial begin
    v = tagged Invalid;
    r = v matches tagged Invalid ? 1 : 0;
  end
endmodule
