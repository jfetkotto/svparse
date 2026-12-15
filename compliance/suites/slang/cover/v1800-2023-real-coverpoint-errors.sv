
real r, q;
covergroup g;
    coverpoint r;

    coverpoint r + 1 {
        bins a[] = default;
        wildcard bins b = {[1:$]} with (item == 1.0);
        bins c = (1.0 => 2.0 => 3.0);
    }

    cross r, q;
endgroup
