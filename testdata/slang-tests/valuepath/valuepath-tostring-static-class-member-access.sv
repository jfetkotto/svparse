
class Foo;
    static logic [3:0] prop;
endclass
module m(input logic [3:0] a); endmodule
module top;
    Foo obj;
    m inst(.a(obj.prop));
endmodule
