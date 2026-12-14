
typedef int TI;
module m #(type T = int);
    int a = TI::x;
    int b = T::x;
endmodule
