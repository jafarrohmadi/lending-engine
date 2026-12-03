import os

files_to_fix = [
    r"internal\pkg\module\repository\collection_repository.go",
    r"internal\pkg\module\repository\company_repository.go",
    r"internal\pkg\module\repository\outbox_repository.go",
    r"internal\pkg\module\repository\product_repository.go",
    r"internal\pkg\module\repository\webhook_repository.go",
    r"internal\pkg\module\model\response\collection_action_response.go",
    r"internal\pkg\module\model\response\collection_case_response.go",
    r"internal\pkg\module\model\response\company_response.go",
    r"internal\pkg\module\model\response\product_response.go",
    r"internal\pkg\module\model\response\webhook_response.go",
]

for rel_path in files_to_fix:
    full_path = os.path.join(r"c:\Users\Jafar Rohmadi\Project\lending-engine-core", rel_path)
    if not os.path.exists(full_path):
        print(f"File not found: {full_path}")
        continue
    
    with open(full_path, "r", encoding="utf-8") as f:
        content = f.read()
    
    # We want to remove the import line
    lines = content.splitlines()
    new_lines = []
    
    target_to_remove = '"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"'
    if "product_response.go" in rel_path:
        target_to_remove = '"github.com/crediq/core/internal/pkg/module/model/aggregate"'
        
    removed = False
    for line in lines:
        if target_to_remove in line:
            print(f"Removing {target_to_remove} from {rel_path}")
            removed = True
            continue
        new_lines.append(line)
        
    if removed:
        with open(full_path, "w", encoding="utf-8", newline="\n") as f:
            f.write("\n".join(new_lines) + "\n")
