
class C;
    parameter int i = 4;
    enum { ASDF = 2 } asdf;

    int foo;
    function void bar();
        C::foo = 1;
    endfunction

    static int foo2;
    static function void bar2(); endfunction
endclass

package P;
    class D;
        typedef int bar;
    endclass
endpackage

module m #(parameter type t = P::D);
    localparam int i = C::i;
    localparam int j = C::ASDF;
    localparam P::D::bar k = 9;
    typedef t::bar tbar;
    localparam tbar l = 9;

    initial begin
        C::foo = 4;
        C::bar();

        C::foo2 = 4;
        C::bar2();
    end
endmodule
