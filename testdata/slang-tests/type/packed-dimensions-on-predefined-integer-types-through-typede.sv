
module top #(parameter type T = int);
    typedef int myint;
    typedef byte mybyte;
    typedef integer myinteger;
    typedef bit [31:0] myvec;
    myint [1:0] mi;
    mybyte [3:0] mb;
    myinteger [1:0] mg;
    T [1:0] mt;
    myvec [1:0] mv;
endmodule
