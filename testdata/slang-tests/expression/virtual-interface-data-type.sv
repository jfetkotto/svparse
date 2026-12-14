
interface Foo;
    logic i;
    modport m(output i);
endinterface

module m;
    Foo f();
    virtual interface Foo a = null;
    virtual Foo.m b = a;

    initial begin
        if (a == b || a == null || a !== null || b === a) begin
        end

        if (a) begin
            b = a ? a : null;
        end

        a = f;
        b = f;
        b = f.m;
        a.i = 1;
        b.i = 0;
    end

    typedef virtual Foo ft;
    int arr[ft];
    initial begin
        arr[a] = 1;
        arr[null] = 3;
    end

    function automatic int bar;
        ft c = null;
        ft d, e;

        int i = (c == null) ? 1 : 0;
        if (c)
            i++;

        c = 'x ? d : e;
        c = d ? null : e;
        return i + (c ? 0 : 1);
    endfunction

    function void baz(virtual Foo asdf);
    endfunction

    Foo farray[3] ();
    initial baz(farray[1]);

    const virtual interface Foo d = null;
    initial begin
        d.i = 1;
    end
endmodule
