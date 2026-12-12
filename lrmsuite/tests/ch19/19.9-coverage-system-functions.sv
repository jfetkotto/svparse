// lrm: 19.9
// expect: pass
// $get_coverage gives the coverage of all covergroup types; the database
// tasks name and load it.
module m;
  real r;
  initial begin
    $set_coverage_db_name("db");
    $load_coverage_db("db");
    r = $get_coverage();
  end
endmodule
