
class A;
    A a;
    int b;
endclass

module m;
    A a = new;
    A b[2];
    int i = int'(a);
endmodule
