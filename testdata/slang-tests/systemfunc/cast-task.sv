
class A;
endclass

class B extends A;
endclass

module m;
    int i;
    int da[];
    A a;
    B b;

    initial begin
        $cast(b, a);
    end
endmodule
