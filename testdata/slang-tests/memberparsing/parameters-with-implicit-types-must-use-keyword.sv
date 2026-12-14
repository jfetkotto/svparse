
module test1 #([7:0] A = 1);
  initial begin
    $display("FAILED");
  end
endmodule

module test2 #(signed A = 1);
  initial begin
    $display("FAILED");
  end
endmodule

module test3 #(parameter real A = 1.0, signed B = 2);
  initial begin
    $display("FAILED");
  end
endmodule
