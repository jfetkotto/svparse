
module m;
    localparam int p[3] = '{3, 1, 2};
    const int q[$] = {1, 2, 3};
    const int aa[int] = '{1:2};
    const int d[] = '{1, 2};
    const string s = "abc";

    function automatic void f(const ref int r[$], input int i[$]);
        r.push_back(1);
        i.push_back(1);
    endfunction

    function automatic int g(); return 0; endfunction

    initial begin
        p.sort();
        p.reverse();
        q.rsort();
        q.shuffle();
        q.delete(0);
        q.push_front(1);
        q.insert(0, 1);
        void'(q.pop_back());
        aa.delete(1);
        d.delete();
        s.putc(0, "x");
        s.itoa(1);
    end
endmodule
