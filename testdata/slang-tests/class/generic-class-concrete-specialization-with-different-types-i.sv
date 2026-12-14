
class Base; endclass
class Derived extends Base; endclass
class Callback #(type T = Base);
  T obj;
endclass
module m;
  Callback #(Derived) cd;
  Callback #(Base) cb;
  initial cb = cd;
endmodule
