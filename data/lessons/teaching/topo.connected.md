# Conexidade

**Espaço conexo:** Um espaço $X$ é conexo se não pode ser escrito como a união disjunta de dois conjuntos abertos não vazios. De forma equivalente, os únicos subconjuntos que são simultaneamente abertos e fechados são o conjunto vazio e o próprio $X$.

## Definição

Decida se $(0, 1)$ união $(2, 3)$ é conexo:

1. Tome $U = (0, 1)$ e $V = (2, 3)$; ambos são abertos no subespaço.
2. Eles são disjuntos, não vazios, e sua união é todo o espaço.
3. Logo, o espaço se separa em dois abertos disjuntos não vazios: ele é desconexo.

Assim, a definição é um teste de separação: uma única separação bem-sucedida em abertos disjuntos não vazios prova a desconexidade.

## Exemplos e caracterizações

Mostre que os racionais $\mathbb{Q}$ são totalmente desconexos:

1. Escolha racionais $p$ abaixo de $q$ e um irracional $r$ estritamente entre eles.
2. Então $(-\infty, r)$ e $(r, \infty)$ são abertos disjuntos em $\mathbb{Q}$ que separam $p$ de $q$.
3. Como todo par se separa desse modo, dois racionais quaisquer não compartilham uma parte conexa.

Portanto, os intervalos em $\mathbb{R}$ são conexos, enquanto $\mathbb{Q}$ se fragmenta completamente: os irracionais cortam entre dois racionais quaisquer.

## Separação por conjuntos abertos

Prove que [0, 1] é conexo por contradição:

1. Suponha que abertos disjuntos não vazios $U, V$ em [0, 1] o cobrem, com 0 em $U$.
2. Seja $s$ o menor ponto de $V$; então $s$ é um limite de pontos de $U$ abaixo dele.
3. Toda vizinhança de $s$ encontra tanto $U$ quanto $V$, logo $s$ não pertence a nenhum dos dois abertos, contradizendo a cobertura.

Assim, os intervalos fechados são conexos: para desconectar um espaço você deve exibir os abertos separadores, e aqui nenhum existe.
