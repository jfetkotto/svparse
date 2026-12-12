// lrm: 8.22
// expect: pass
module m;
  class Shape; virtual function real area(); return 0; endfunction endclass
  class Circle extends Shape;
    real r;
    virtual function real area(); return 3.14 * r * r; endfunction
  endclass
  class Square extends Shape;
    real s;
    virtual function real area(); return s * s; endfunction
  endclass
  Shape list [$];
  real total;
  initial begin
    Circle c = new; Square q = new;
    list.push_back(c); list.push_back(q);
    foreach (list[i]) total += list[i].area();
  end
endmodule
