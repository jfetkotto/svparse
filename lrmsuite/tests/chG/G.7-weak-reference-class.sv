// lrm: G.7
// expect: pass
// std::weak_reference is parameterized by the class it refers to.
module m;
  class C; endclass
  weak_reference #(C) w;
  C c;
  initial begin
    c = new;
    w = new(c);
  end
endmodule
