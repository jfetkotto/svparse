// lrm: 8.26.4
// expect: error
// kind: semantic
interface class ic;
  pure virtual function void f();
endclass
module m;
  initial begin
    ic x;
    x = new;
  end
endmodule
