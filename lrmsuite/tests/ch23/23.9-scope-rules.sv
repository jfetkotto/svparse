// lrm: 23.9
// expect: pass
module m;
  int a;
  int b;
  initial begin
    int a;
    a = 1;
    b = 2;
    begin : inner
      int a;
      a = 3;
      m.a = 4;
    end
  end
endmodule
