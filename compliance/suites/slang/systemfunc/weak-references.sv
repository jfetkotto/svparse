
module m;
    class A;
    endclass

    A a = new;
    weak_reference #(A) ref1 = new (a);
    weak_reference #(A) ref2 = new (a);

    longint l = weak_reference #(A)::get_id(a);

    initial begin
        assert(ref1 != ref2);
        assert(ref1.get() == ref2.get());

        ref1.clear();
        ref2.clear();
    end
endmodule
