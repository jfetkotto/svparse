// lrm: 9.3.5
// expect: pass
module m;
  int x;
  initial begin
    lab1: x = 1;
    lab2: if (x) x = 2;
    lab3: begin x = 3; end
  end
endmodule
