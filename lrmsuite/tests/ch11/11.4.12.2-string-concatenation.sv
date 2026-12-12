// lrm: 11.4.12.2
// expect: pass
module m;
  string a, b, c;
  initial begin
    c = {a, b};
    c = {a, "x"};
    c = {"x", "y"};
    c = {3{"ab"}};
    c = {2{a}};
  end
endmodule
