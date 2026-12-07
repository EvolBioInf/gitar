usage="Usage: bash gitar.sh [-h] -o <owner> -r <repo> -t <token>"
usage="$usage\nMonitor GIthub Traffic At Repositories."
usage="$usage\nExample: bash gitar.sh -o EvolBioInf -r gitar -t 007\n"
while getopts o:r:t:h opt; do
    case $opt in
	o) optO=$OPTARG ;;
	r) optR=$OPTARG ;;
	t) optT=$OPTARG ;;
	h) printf "$usage" && exit ;;
	*) printf "$usage" && exit ;;
    esac
done
if [[ "$optO" = "" || "$optR" = "" || "$optT" = "" ]]; then
    printf "$usage"
    exit
fi
echo "Views"
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $optT" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/repos/$optO/$optR/traffic/views
echo "Clones"
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $optT" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/repos/$optO/$optR/traffic/clones
