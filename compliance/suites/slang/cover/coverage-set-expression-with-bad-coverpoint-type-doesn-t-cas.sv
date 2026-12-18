
module top;
    typedef bit [3:0] q_t[$];
    function automatic q_t masks(int n);
        for (int i = 0; i < n; i++) masks.push_back(1 << i);
    endfunction
    covergroup cg(int n) with function sample();
        cp: coverpoint nosuch { bins single[] = masks(n); }
    endgroup
    cg c = new(3);
endmodule
