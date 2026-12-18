
real a, b;
parameter real ZSTATE = -100.0;
parameter int XSTATE = 100;

covergroup cg_real_value;
    cvp_a: coverpoint a {
        bins highz = {[ZSTATE+/-0.1]};
        bins x_st = {[XSTATE+%-1.0]};
        bins a1[] = {[0.75:0.85]};
        bins a2[3] = {[0.75:0.85]};
        bins a3[] = {[1.0:5.0]};
        bins a4[] = {[1.0:2.0]};
        bins a5 = {[0.1:$]};
        bins a6 = default;
    }

    cvp_b: coverpoint b {
        type_option.real_interval = 0.01;
        bins xstate = {XSTATE};
        bins b1[] = {[0.75:0.85]};
        bins b2[] = {[0.75:0.85], [0.90:0.92]};
        bins b3[] = {[0.75:0.80], 0.902};
        bins b4[] = {[0.75:0.80], 0.752};
        bins b5[] = {[0.75:0.85], [0.753+/-0.01], 0.902};
    }

    ab_cross: cross cvp_a, cvp_b {
        bins az_and_bx = binsof(cvp_a.highz) && binsof(cvp_b.xstate);
        ignore_bins others = !binsof(cvp_a.highz) || !binsof(cvp_b.xstate);
    }
endgroup
