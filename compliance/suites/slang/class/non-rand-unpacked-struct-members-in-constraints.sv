
class C;
    typedef struct { int first; int second; bit [3:0][1:0] ids; rand int r; } data_t;
    rand data_t data;
    constraint c1 { solve data.first before data.r; }
    constraint c2 { disable soft data.second; disable soft data.r; }

    // Uniqueness items can be state variables, so no warning here.
    constraint c3 { unique {data.ids[0], data.ids[1]}; }
endclass
