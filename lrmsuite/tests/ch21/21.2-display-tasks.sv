// lrm: 21.2 21.2.1 21.2.1.1 21.2.1.2 21.2.1.3 21.2.1.4 21.2.1.5 21.2.1.6 21.2.1.7
// expect: pass
module m;
  int i; real r; logic [7:0] v; string s; time t; logic [3:0] x;
  initial begin
    $display;
    $display();
    $display("plain");
    $display("%d %0d %5d %-5d %b %o %h %x %c", i, i, i, i, v, v, v, v, v);
    $display("%s %0s", s, s);
    $display("%e %f %g %10.3f", r, r, r, r);
    $display("%t %0t", t, t);
    $display("%m %%");
    $display("%v %p %0p", x, i, i);
    $display("%u %z", v, v);
    $display("%l");
    $display("a", i, "b", r);
    $displayb(v);
    $displayo(v);
    $displayh(v);
    $write("x");
    $writeb(v);
    $writeo(v);
    $writeh(v);
    $display("%0d%s", 1, "s");
  end
endmodule
