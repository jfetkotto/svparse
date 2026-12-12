// lrm: 6.24.2 8.16
// expect: pass
module m;
  class Base; endclass
  class Derived extends Base; endclass
  Base b;
  Derived d, e;
  initial begin
    d = new;
    b = d;
    if (!$cast(e, b)) $display("failed");
    $cast(d, b);
  end
endmodule
