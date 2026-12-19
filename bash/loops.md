
## for each

```bash
home="/home/username"
redundant_files=("$home/redundantfiles/file1" "$home/redundantfiles/file2")

for y in "${redundant_files[@]}"; do
    rm "$y"
done

for ((i=0; i < "${#redundant_files[@]}"; ++i)); do
    rm "${redundant_files[$i]}"
done

```