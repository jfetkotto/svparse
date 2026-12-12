// lrm: 18.10
// expect: pass
module m;
  class C;
    rand int a;
    bit mode;
    constraint c { if (mode) a > 0; else a < 0; }
    constraint d { a inside {[1:10]}; }
  endclass
  C c;
  initial begin c = new; c.mode = 1; c.d.constraint_mode(0); void'(c.randomize()); end
endmodule
