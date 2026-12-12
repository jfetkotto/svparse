// lrm: 7.3.2
// expect: pass
module m;
  typedef union tagged { void Invalid; int Valid; } vint_t;
  vint_t v;
  initial begin
    v = tagged Invalid;
    v = tagged Valid (5);
    case (v) matches
      tagged Invalid: $display("invalid");
      tagged Valid .n: $display(n);
    endcase
    if (v matches tagged Valid .k &&& k > 3) $display("big");
  end
endmodule
