// lrm: 8.30.4 8.30
// expect: pass
// clear() drops the reference, so get() returns null.
module m;
  class C; endclass
  C c;
  weak_reference #(C) w;
  longint id1, id2;
  initial begin
    c = new;
    w = new(c);
    w.clear();
    if (w.get() != null) $error("clear");
  end
endmodule
