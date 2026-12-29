// lrm: 23.6 9.3.5
// expect: pass
// A label names the block it is before, the one of the loop, or one around any
// other statement.
module m;
  int r;
  initial begin : b
    k: begin
      static int x;
      r = m.b.k.x;
    end
    l: for (int i = 0; i < 2; i++)
      if (i == 1) disable m.b.l;
    w: while (r > 0) r--;
  end
  initial disable m.b.w;
endmodule
