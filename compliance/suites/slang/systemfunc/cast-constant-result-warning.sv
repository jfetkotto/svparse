
class A;
endclass

class B extends A;
endclass

class C;
endclass

module m;
    int i;
    real r;
    int d[];
    A a;
    B b;
    C c;
    enum { Q, R } e;

    initial begin
        // These should warn: always succeeds (B is a subtype of A)
        $cast(a, b);
        $cast(a, null);

        // This should warn: always fails (A and C are unrelated)
        $cast(a, c);
        $cast(c, a);

        // Non-class dest with cast-compatible src: always succeeds
        if ($cast(i, r)) begin end

        // These should NOT warn: result depends on the runtime type of 'a'
        $cast(b, a);

        // Aggregate types require assignment compatibility
        $cast(i, d);

        // Enum dests with a constant source can be checked at compile time
        $cast(e, 1);
        $cast(e, 2);
    end
endmodule
