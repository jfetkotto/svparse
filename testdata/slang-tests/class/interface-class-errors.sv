
interface class I;
endclass

class A extends I;
endclass

class B implements A;
endclass

interface class J extends A;
endclass

module m;
    initial begin
        automatic I i = new;
    end
endmodule
