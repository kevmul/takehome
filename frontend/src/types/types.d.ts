type ReporingDTO = {
  data: {
    reporting_entity_name: string;
    reporting_entity_type: string;
    last_updated_on: string; // Date
    version: string;
    reporting_structure: ReportingStructureDto[]
  }
}

type ReportFile = {
  description: string;
  location: string; // URL to use later
}
type ReportingStructureDto = {
  allowed_amount_file: ReportFile;
  in_network_files: ReportFile[];
  reporting_plans: ReportingPlanDto[];
}
type ReportingPlanDto = {
  plan_name: string;
  plan_id_type: string;
  plan_id: string;
  plan_market_type: string;
  issuer_name: string;
}

interface PaginatedData<T> {
  currentPage: number;
  data: T[];
  limit: number;
  total: number;
  totalPages: number;
}

type PlanDto = {
  billing_code: number
  billing_code_type: string
  billing_code_type_version: string
  description: string
  name: string
  negotiated_rates: NegotiatedRateDto[]
  negotiated_argument: null
}

type NegotiatedRateDto = {
  negotiated_prices: number[]
  provider_references: number[]
}
