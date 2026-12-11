// lrm: 19.8 19.9 20.13
// expect: pass
module m (input logic [3:0] a);
  covergroup cg; cp: coverpoint a; endgroup
  cg c = new;
  real r;
  initial begin
    c.sample();
    c.start();
    c.stop();
    r = c.get_coverage();
    r = c.get_inst_coverage();
    r = cg::get_coverage();
    c.set_inst_name("x");
    r = c.cp.get_coverage();
    r = c.cp.get_inst_coverage();
    c.cp.start();
    c.cp.stop();
    r = $get_coverage();
    $set_coverage_db_name("db");
    $load_coverage_db("db");
    r = $coverage_control(0, 0, 0, "m");
    r = $coverage_get_max(0, 0, "m");
    r = $coverage_get(0, 0, "m");
    $coverage_merge(0, "n");
    $coverage_save(0, "n");
  end
endmodule
