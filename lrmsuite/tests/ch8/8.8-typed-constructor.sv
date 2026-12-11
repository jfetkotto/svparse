// lrm: 8.8
// expect: pass
module m;
  class Base; endclass
  class Derived extends Base; endclass
  Base b;
  initial b = Derived::new;
endmodule
