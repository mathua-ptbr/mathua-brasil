# Grupos Livres

**Grupo livre:** $F(S)$ sobre um conjunto $S$ é o grupo das palavras reduzidas em $S$ sem relações além do cancelamento: todo grupo com $|S|$ geradores é um quociente dele. Livre significa maximamente sem restrições.

## Resolvido: F_1 é Z

Reduza palavras em um gerador $a$:
1. Toda palavra se reduz a $a^n$ para algum inteiro $n$ ($n$ negativo para os inversos).
2. A aplicação $a^n \mapsto n$ é uma bijeção que respeita a operação.
3. Logo $F_1 \cong \mathbb Z$: o grupo livre de posto 1 é apenas os inteiros.

Assim, a liberdade sobre um gerador não acrescenta nada além da aritmética dos inteiros.

## Resolvido: F_2 é não abeliano

Compare $aba^{-1}b^{-1}$ com a identidade:
1. Nenhum cancelamento é possível: a palavra já está reduzida e é não vazia.
2. Em particular $ab \neq ba$: os geradores não comutam.
3. Logo $F_2$ é não abeliano; dois geradores livres já escapam da comutatividade.

Assim, as relações são a única fonte de comutatividade; sem nenhuma imposta, até dois geradores permanecem selvagens.

## Abelianização

Matar todos os comutadores colapsa $F_n$ em $\mathbb Z^n$: $F_n/[F_n, F_n] \cong \mathbb Z^n$. A abelianização conta os geradores e esquece todo o resto.
