
class xyz;
    covergroup cov1;
        coverpoint analysis_txn.we;
    endgroup

    typedef struct packed { bit we; } txn_t;
    txn_t analysis_txn;

    function new(); cov1 = new; endfunction
endclass
