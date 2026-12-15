
package p;
    enum logic [$bits(p::A):0] { A } a;
endpackage

class C;
    typedef enum logic [$bits(C::B):0] { B } t;
endclass

module m;
    enum logic [$bits(m.D):0] { D } d;
    typedef enum logic [$bits(type(m.E)):0] { E } e_t;
    enum logic [$bits(m.f2):0] { F } f1, f2;
    enum logic [$bits(m.G):0] { H } g;
    enum logic [$bits(m.g):0] { G } h;
endmodule
