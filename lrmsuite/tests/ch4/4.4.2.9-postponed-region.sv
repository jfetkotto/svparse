// lrm: 4.4.2.9
// expect: pass
// $strobe and $monitor print in the Postponed region, after the time step's
// values have settled.
module m;
  logic a;
  initial begin
    a = 0;
    $strobe("a is %b", a);
    $monitor("a is %b", a);
    a = 1;
  end
endmodule
