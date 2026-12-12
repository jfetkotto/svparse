// lrm: 8.30.1
// expect: pass
class c;
  int v;
endclass
module m;
  c obj = new;
  weak_reference #(c) w = new(obj);
  initial begin
    c r = w.get();
    w.clear();
  end
endmodule
