
module m;
  initial begin
    automatic int a = 1;
    static logic [$bits(a)-1:0] b;
  end
endmodule

class C;
    int a;
    static int b = $bits(a);
endclass
