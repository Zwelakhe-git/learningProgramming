
```bash
questions_solved_by_project_metrologies=(
    "эффективность процесса",
    "результативность",
    "производительность",
    "качество продукта"
)

give_all_reasons(){
    printf '%s\n' "${questions_solved_by_project_metrologies[@]}"
}

give_first_reason(){
    echo "${questions_solved_by_project_metrologies[0]}"
}

add_new_reason(){
    local reason=${1}
    questions_solved_by_project_metrologies+=("$reason")
}

give_array_length() {
    echo "${#questions_solved_by_project_metrologies[@]}"
}
```