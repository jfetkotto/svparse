
interface Iface;
endinterface

int foo;
module m(input int i = 1, j = foo, output int k = 3, Iface iface = 4);
endmodule

module top;
    Iface iface();
    m m1(.iface);
endmodule
