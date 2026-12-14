
class C;
    (* maybe_unused *) function bit f();
        bit a;
        int rc = std::randomize(a);
        assert(rc != 0);
        return a;
    endfunction
endclass

module m;
    string a = "foo", s = "a 3";
    int b = 0;
    enum { A, B } e;
    initial begin
        $cast(e, e);
        void'($sscanf(s, "%s %d", a, b));
    end

    (* unused *) int q = b + a.len;
endmodule
