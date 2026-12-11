// lrm: 6.16.9 6.16.10 6.16.11 6.16.12 6.16.13 6.16.14 6.16.15
// expect: pass
module m;
  string s = "42", h = "ff", o = "17", b = "101", r2 = "3.5", t;
  int n;
  real r;
  initial begin
    n = s.atoi();
    n = h.atohex();
    n = o.atooct();
    n = b.atobin();
    r = r2.atoreal();
    t.itoa(42);
    t.hextoa(255);
    t.octtoa(8);
    t.bintoa(5);
    t.realtoa(2.5);
  end
endmodule
