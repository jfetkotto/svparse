
real r;
covergroup g;
    a: coverpoint r { ignore_bins ig = {1.0}; }
    b: coverpoint r { illegal_bins il = {1.0}; }
    c: coverpoint r { ignore_bins ig = {1.0}; illegal_bins il = {2.0}; }
    d: coverpoint r { bins x = {[0.0:1.0]}; ignore_bins ig = {2.0}; }
    e: coverpoint r { bins x = {[0.0:1.0]}; bins s = default sequence; }
endgroup
