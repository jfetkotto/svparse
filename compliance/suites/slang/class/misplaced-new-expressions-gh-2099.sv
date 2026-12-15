
class C; endclass
typedef int da_t[];

function automatic C make(); return new; endfunction
function automatic da_t make_array(); return new[3]; endfunction
function automatic void with_default(C c = new); endfunction

module top;
    C c, e;
    C q[$];
    int d[];
    bit b;
    function automatic void take(C c); endfunction
    initial begin
        c <= new;
        d <= new[4];
        c = b ? new : null;
        c = (new);
        q = '{new};
        e = (c = new);
        take(new);
        q = '{new, new};
        e <= new c;
    end
endmodule

class D;
    C c1 = new;
    covergroup cg; endgroup
    function new;
        static C c2 = new;
        int arr[] = new[3];
        cg = new;
        c1 = new;
        c1 = C::new;
        c1 = new c1;
        arr = new[4](arr);
        for (C c3 = new; c3 != null; c3 = null) begin end
    endfunction
endclass

class E extends D;
    function new;
        super.new();
    endfunction
endclass
