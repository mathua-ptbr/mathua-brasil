# Topologia Produto

**Topologia produto:** Para espaços $X_i$, o produto carrega a topologia mais grosseira que torna cada projeção $\pi_j$ contínua. Um aberto básico restringe apenas finitas coordenadas; as demais permanecem como espaços inteiros.

## Resolvido: produtos finitos

Descreva um aberto básico em $[0, 1]\times[0, 1]$:

1. Escolha abertos $U_1$ no primeiro fator e $U_2$ no segundo, por exemplo $U_1=(0, 1/2)$ e $U_2=(1/4, 3/4)$.
2. Forme $U_1\times U_2$: um retângulo que restringe ambas as coordenadas.
3. Todo aberto do produto é uma união de tais retângulos, e cada projeção os envia em abertos.

Assim, produtos finitos são simples: os abertos básicos são produtos de abertos, e produtos finitos de espaços compactos permanecem compactos.

## Resolvido: produtos infinitos vs a caixa

Compare as duas topologias em $\mathbb{R}^{\mathbb{N}}$:

1. Um aberto básico do produto tem a forma $U_1\times\cdots\times U_k\times\mathbb{R}\times\cdots$: todos, exceto finitos fatores, são o espaço inteiro.
2. Um aberto básico da caixa permite que todo fator seja próprio, por exemplo $(-1/n, 1/n)$ na coordenada $n$ para todo $n$.
3. Esse aberto da caixa não contém nenhum aberto básico do produto em torno da sequência nula, logo a caixa é estritamente mais fina.

Assim, em produtos infinitos a topologia caixa tem genuinamente mais abertos; apenas finitas coordenadas podem ser restringidas na topologia produto.

## Resolvido: as projeções são contínuas

Verifique $\pi_3:\prod_i X_i\to X_3$:

1. Tome um aberto $V$ em $X_3$.
2. Sua pré-imagem é $X_1\times X_2\times V\times X_4\times\cdots$, restringindo apenas uma coordenada.
3. Essa pré-imagem é básico-aberta pela regra da restrição finita, logo $\pi_3$ é contínua.

Assim, cada projeção é contínua por construção, e $\mathbb{R}^{\mathbb{N}}$ com essa topologia é até metrizável.
