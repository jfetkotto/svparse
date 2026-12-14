
module test;
  typedef T;
  typedef enum T {
    A, B
  } T;

  initial begin
    $display("FAILED");
  end
endmodule
