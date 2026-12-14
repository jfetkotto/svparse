
class coverage;
    protected int expected_size = 64;
    local int ls = 3;
    int size;
    bit valid;

    covergroup cg(int lim);
        size_cp: coverpoint size;
        valid_cp: coverpoint valid;
        size_cross: cross size_cp, valid_cp {
            illegal_bins a = !binsof(size_cp) intersect {expected_size, ls, lim};
            bins b = binsof(size_cp) with (size_cp > expected_size);
            bins c = size_cross with (size_cp > ls);
        }
    endgroup
endclass
