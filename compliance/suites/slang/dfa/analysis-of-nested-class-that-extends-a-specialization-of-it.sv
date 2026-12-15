
package p;
    class Base #(type T = int);
        T t;
        class Config extends Base #(real);
            class Inner extends Base #(byte); endclass
        endclass
    endclass
endpackage

class Base2 #(type T = int);
    class Config extends Base2 #(real); endclass
endclass

module m;
endmodule
