# Subestruturas e imersões elementares

Uma subestrutura simples $\mathcal{A} \subseteq \mathcal{M}$ concorda com sua estrutura ambiente $\mathcal{M}$ apenas em fórmulas sem quantificadores: uma equação como $\exists y\,(y^2 = 2)$ pode falhar em $\mathbb{Q}$ enquanto vale em $\mathbb{R}$. Uma **subestrutura elementar** $\mathcal{A} \preceq \mathcal{M}$ exige muito mais — toda fórmula de primeira ordem com parâmetros de $A$ deve ter exatamente o mesmo valor-verdade em $\mathcal{A}$ e em $\mathcal{M}$. As imersões elementares generalizam essa inclusão para aplicações entre estruturas, formando os morfismos da teoria dos modelos e sustentando as cadeias elementares e as construções de Tarski-Vaught.

## Subestruturas versus subestruturas elementares

Se $\mathcal{A} \subseteq \mathcal{M}$ é uma subestrutura, toda fórmula atômica — e, portanto, toda fórmula sem quantificadores — com parâmetros $\bar{a} \in A^n$ tem valor-verdade idêntico em $\mathcal{A}$ e $\mathcal{M}$. Fórmulas existenciais transferem-se para cima ($\mathcal{A} \models \exists y\,\varphi(\bar{a}, y) \implies \mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$) e fórmulas universais transferem-se para baixo, mas o valor-verdade de fórmulas quantificadas arbitrárias pode mudar. Uma subestrutura $\mathcal{A} \subseteq \mathcal{M}$ é **elementar** ($\mathcal{A} \preceq \mathcal{M}$) quando $\mathcal{A} \models \varphi(\bar{a}) \iff \mathcal{M} \models \varphi(\bar{a})$ vale para *todas* as $\mathcal{L}$-fórmulas $\varphi(\bar{x})$ e todos os $\bar{a} \in A^n$.

## Imersões elementares e o diagrama elementar

Uma aplicação $j \colon M \to N$ é uma **imersão elementar** ($j \colon \mathcal{M} \preceq \mathcal{N}$) se, para toda fórmula $\varphi(x_1, \dots, x_n)$ e todo $\bar{a} \in M^n$, $\mathcal{M} \models \varphi(\bar{a}) \iff \mathcal{N} \models \varphi(j(\bar{a}))$. Testar em $x_1 = x_2$ força $j$ a ser injetora, e testar em fórmulas atômicas mostra que $j$ é uma $\mathcal{L}$-imersão cuja imagem $j(\mathcal{M})$ é uma subestrutura elementar de $\mathcal{N}$. Equivalentemente, expandir $\mathcal{L}$ por constantes $\{c_a : a \in M\}$ dá o **diagrama elementar** $\mathrm{ElDiag}(\mathcal{M}) = \mathrm{Th}(\mathcal{M}_M)$; os modelos de $\mathrm{ElDiag}(\mathcal{M})$ correspondem precisamente às imersões elementares de $\mathcal{M}$.

## Teste de Tarski-Vaught e uniões de cadeias elementares

Verificar todas as fórmulas para confirmar $\mathcal{A} \preceq \mathcal{M}$ é impraticável, então a teoria dos modelos recorre ao **teste de Tarski-Vaught**: um subconjunto não vazio $A \subseteq M$ é o universo de uma subestrutura elementar se, e somente se, para toda fórmula $\varphi(\bar{x}, y)$ e todo $\bar{a} \in A^n$, sempre que $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, existe uma testemunha $b \in A$ com $\mathcal{M} \models \varphi(\bar{a}, b)$. Aplicar esse teste a uma cadeia ascendente $\mathcal{M}_0 \preceq \mathcal{M}_1 \preceq \dots$ prova o **Teorema das Cadeias Elementares de Tarski**: a união $\bigcup_\alpha \mathcal{M}_\alpha$ é uma extensão elementar de cada $\mathcal{M}_\beta$ na cadeia.

## Definição

Sejam $\mathcal{M}$ e $\mathcal{N}$ $\mathcal{L}$-estruturas.
1. Uma função $j \colon M \to N$ é uma **imersão elementar** ($j \colon \mathcal{M} \preceq \mathcal{N}$) se, e somente se, para toda $\mathcal{L}$-fórmula $\varphi(x_1, \dots, x_n)$ e todo $(a_1, \dots, a_n) \in M^n$, $\mathcal{M} \models \varphi(a_1, \dots, a_n) \iff \mathcal{N} \models \varphi(j(a_1), \dots, j(a_n))$.
2. $\mathcal{A}$ é uma **subestrutura elementar** de $\mathcal{M}$ ($\mathcal{A} \preceq \mathcal{M}$) se, e somente se, $A \subseteq M$ e a aplicação de inclusão $\iota \colon A \hookrightarrow M$ é uma imersão elementar.

## Teorema

**Teste de Tarski-Vaught.** Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura e seja $A \subseteq M$ não vazio. Então $A$ é o domínio de uma subestrutura elementar $\mathcal{A} \preceq \mathcal{M}$ se, e somente se, para toda $\mathcal{L}$-fórmula $\varphi(\bar{x}, y)$ e todo $\bar{a} \in A^n$,
$$\mathcal{M} \models \exists y\,\varphi(\bar{a}, y) \implies \exists b \in A\ \bigl(\mathcal{M} \models \varphi(\bar{a}, b)\bigr).$$

## Demonstração

A necessidade é imediata: se $\mathcal{A} \preceq \mathcal{M}$ e $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, então $\mathcal{A} \models \exists y\,\varphi(\bar{a}, y)$, logo algum $b \in A$ satisfaz $\mathcal{A} \models \varphi(\bar{a}, b)$ e, portanto, $\mathcal{M} \models \varphi(\bar{a}, b)$. Para a suficiência, note primeiro que $A$ é fechado sob constantes e funções: para qualquer $c \in \mathcal{C}$, $\mathcal{M} \models \exists y\,(y = c)$ força uma testemunha $b \in A$ com $b = c^{\mathcal{M}}$; para qualquer $f \in \mathcal{F}$ e $\bar{a} \in A^k$, $\mathcal{M} \models \exists y\,(y = f(\bar{a}))$ força $f^{\mathcal{M}}(\bar{a}) \in A$. Assim, $A$ define uma subestrutura $\mathcal{A} \subseteq \mathcal{M}$. Agora prove $\mathcal{A} \models \psi(\bar{a}) \iff \mathcal{M} \models \psi(\bar{a})$ por indução estrutural sobre $\psi$. As fórmulas atômicas concordam porque $\mathcal{A} \subseteq \mathcal{M}$; a negação e a conjunção passam diretamente. Para $\psi = \exists y\,\theta(\bar{x}, y)$, se $\mathcal{A} \models \exists y\,\theta(\bar{a}, y)$, escolha $b \in A$ com $\mathcal{A} \models \theta(\bar{a}, b)$, obtendo $\mathcal{M} \models \theta(\bar{a}, b)$ pela hipótese de indução e, portanto, $\mathcal{M} \models \exists y\,\theta(\bar{a}, y)$. Reciprocamente, se $\mathcal{M} \models \exists y\,\theta(\bar{a}, y)$, a hipótese de Tarski-Vaught fornece $b \in A$ com $\mathcal{M} \models \theta(\bar{a}, b)$, logo $\mathcal{A} \models \theta(\bar{a}, b)$ pela hipótese de indução e, portanto, $\mathcal{A} \models \exists y\,\theta(\bar{a}, y)$.

## Exemplo resolvido

Considere $(\mathbb{Q}, <) \subseteq (\mathbb{R}, <)$. Como a DLO tem eliminação de quantificadores, toda fórmula $\varphi(\bar{a}, y)$ em $\{<\}$ com $\bar{a} \in \mathbb{Q}^n$ define uma combinação booleana finita de intervalos abertos e pontos com extremidades em $\mathbb{Q}$. Qualquer intervalo aberto não vazio $(a_i, a_j)$ em $\mathbb{R}$ com extremidades racionais contém uma testemunha racional $b = (a_i + a_j)/2 \in \mathbb{Q}$. Assim, o teste de Tarski-Vaught é satisfeito e $(\mathbb{Q}, <) \preceq (\mathbb{R}, <)$. Para uma verificação relacional finita, considere o grafo completo $K_n$ sobre $n$ vértices: o número de imersões de $K_k$ em $K_n$ é o fatorial decrescente $n(n-1)\cdots(n-k+1)$, enquanto somente quando $k = n$ uma imersão pode ser elementar (pois $K_n \models \sigma_{=n}$).

## Contraexemplo

Uma subestrutura $\mathcal{A} \subseteq \mathcal{M}$ pode satisfazer $\mathcal{A} \cong \mathcal{M}$ (e, portanto, $\mathcal{A} \equiv \mathcal{M}$) e ainda assim não ser uma subestrutura *elementar*. Seja $\mathcal{M} = (\mathbb{N}, <)$ e seja $\mathcal{A} = (\mathbb{N} \setminus \{0\}, <)$. A translação $n \mapsto n + 1$ é um isomorfismo $\mathcal{M} \cong \mathcal{A}$, logo $\mathcal{A} \equiv \mathcal{M}$. No entanto, a fórmula $\varphi(x) \equiv \exists y\,(y < x)$ com parâmetro $a = 1 \in A$ vale em $\mathcal{M}$ (testemunhada por $0 < 1$) enquanto falha em $\mathcal{A}$ (onde 1 é o elemento mínimo). Portanto, $\mathcal{A} \not\preceq \mathcal{M}$.

### Erro comum

Os estudantes frequentemente supõem que $\mathcal{A} \subseteq \mathcal{M}$ e $\mathcal{A} \equiv \mathcal{M}$ juntos implicam $\mathcal{A} \preceq \mathcal{M}$. A equivalência elementar verifica apenas sentenças sem parâmetros, enquanto $\mathcal{A} \preceq \mathcal{M}$ exige concordância em todas as fórmulas com *parâmetros* de $A$, como prova o contraexemplo $(\mathbb{N} \setminus \{0\}, <) \subseteq (\mathbb{N}, <)$.

## Conceitos relacionados

Esta lição baseia-se em Estruturas e interpretações e em Equivalência elementar. Ela fornece a base para o Método de vaivém.
