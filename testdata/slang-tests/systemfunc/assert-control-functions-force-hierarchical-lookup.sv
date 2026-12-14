
module top();
  m m1();
endmodule

module m();
  initial begin
    $assertoff(0, m);
  end
endmodule
