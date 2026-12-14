
class A;
    rand constraint c1 { 1; }
    pure constraint c2 { 1; }

    static constraint c3 { 1; }
    constraint c4 { 1; }

    static function foo;
        c4.constraint_mode(1);
    endfunction

    rand int a;
    static constraint c5 { a > 1; }
endclass

module m;
    initial begin
        A::c3.constraint_mode(1);
        A::c4.constraint_mode(1);
    end
endmodule
