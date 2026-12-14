
interface class A;
    pure virtual function void a();
endclass

interface class X extends X;
    pure virtual function void f();
endclass

interface class Y #(int N = 1) extends Y, A;
    pure virtual function void g();
endclass

interface class Z extends A;
endclass

module top;
    X x;
    Y y;
    Z z;
endmodule
