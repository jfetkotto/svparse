
class B #(type T = int);
    T t;
endclass

class E extends B #(enum { A, C });
    function automatic int get();
        t = C;
        return $bits(t);
    endfunction
endclass

module m;
    E e = new;
    int i = e.t;
    logic [$bits(e.t) - 1:0] v;
endmodule
