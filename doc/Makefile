SRC1 =   gitar.tex util.tex
SRC2 =   header.tex gitarDoc.tex ../gitar/json.tex visits.tex clones.tex intro.tex

date = $(shell bash ../scripts/getDate.sh)
version = $(shell bash ../scripts/getVersion.sh)

all: $(SRC1) gitarDoc.pdf
%.tex:	../*/%.org gitarDoc.tex
	bash ../scripts/org2nw $< | awk -f ../scripts/preWeave.awk | noweave -n -x | sed 's/_test/\\_test/g' > $@
gitarDoc.pdf: gitarDoc.tex $(SRC1) $(SRC2)
	echo $(date) | tr '_' ' ' > date.txt
	echo $(version) | tr '-' ' ' | awk '{printf "%s", $$1; if ($$2) printf "-%s", $$2; printf "\n"}' > version.txt
	latex gitarDoc.tex
	latex gitarDoc.tex
	dvipdf -dALLOWPSTRANSPARENCY gitarDoc
publish: gitarDoc.pdf
	if [ -d /mnt/c/Users/haubold/ownCloud\ -\ haubold@evolbio.mpg.de@owncloud.gwdg.de/docs/ ]; then \
		cp gitarDoc.pdf /mnt/c/Users/haubold/ownCloud\ -\ haubold@evolbio.mpg.de@owncloud.gwdg.de/docs/; \
	fi
clean:
	rm -f gitarDoc.pdf gitarDoc.ps gitarDoc.dvi gitarDoc.aux $(SRC1) 
