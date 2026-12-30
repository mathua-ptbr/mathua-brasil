# Equivalência elementar

Duas estruturas matemáticas podem parecer bastante diferentes em tamanho ou em construção conjuntista e, ainda assim, satisfazer exatamente as mesmas sentenças de primeira ordem. Por exemplo, a ordem dos racionais $(\mathbb{Q}, <)$ é enumerável, enquanto a ordem dos reais $(\mathbb{R}, <)$ é não enumerável, mas nenhuma sentença de primeira ordem na linguagem $\{<\}$ consegue distingui-las. A equivalência elementar formaliza essa indistinguibilidade de primeira ordem, separando o isomorfismo da concordância de teorias completas e fornecendo a base para classificar modelos por posto de quantificadores e jogos de Ehrenfeucht-Fraïssé.

## Teorias completas e equivalência elementar

Para qualquer $\mathcal{L}$-estrutura $\mathcal{M}$, sua **teoria completa** é $\mathrm{Th}(\mathcal{M}) = \{\sigma \in \mathrm{Sent}(\mathcal{L}) : \mathcal{M} \models \sigma\}$. Duas $\mathcal{L}$-estruturas $\mathcal{M}$ e $\mathcal{N}$ são **elementarmente equivalentes**, escrito $\mathcal{M} \equiv \mathcal{N}$, se $\mathrm{Th}(\mathcal{M}) = \mathrm{Th}(\mathcal{N})$. Como $\mathrm{Th}(\mathcal{M})$ contém cada sentença ou sua negação, $\mathcal{M} \equiv \mathcal{N}$ é uma relação de equivalência sobre a classe de todas as $\mathcal{L}$-estruturas, estritamente mais grossa que o isomorfismo $\mathcal{M} \cong \mathcal{N}$ em estruturas infinitas.

## Estruturas finitas: isomorfismo equivale à equivalência elementar

Em domínios finitos, a lógica de primeira ordem com igualdade consegue descrever uma estrutura completamente a menos de isomorfismo. Se $\mathcal{M}$ tem universo finito $M = \{a_1, \dots, a_n\}$ em uma assinatura finita, uma única **sentença característica à la Scott** $\chi_{\mathcal{M}}$ afirma que existem exatamente $n$ elementos distintos satisfazendo o diagrama atômico completo (todas as identidades de constantes, tabelas de funções e pertinências a relações) de $\mathcal{M}$. Consequentemente, para estruturas finitas em uma assinatura finita, $\mathcal{M} \equiv \mathcal{N}$ vale se e somente se $\mathcal{M} \cong \mathcal{N}$.

## Posto de quantificadores e equivalência de Ehrenfeucht-Fraïssé

Para analisar a equivalência elementar de forma incremental, estratificam-se as fórmulas pelo **posto de quantificadores** $\mathrm{qr}(\varphi)$: fórmulas atômicas têm posto 0, conectivos booleanos tomam o posto máximo das subfórmulas e cada $\forall x$ ou $\exists x$ aumenta o posto em 1. Escreve-se $\mathcal{M} \equiv_k \mathcal{N}$ quando $\mathcal{M}$ e $\mathcal{N}$ concordam em todas as sentenças de posto de quantificadores no máximo $k$. Duas estruturas são elementarmente equivalentes se e somente se $\mathcal{M} \equiv_k \mathcal{N}$ para todo $k \in \mathbb{N}$, o que por sua vez corresponde a o Duplicador ter uma estratégia vencedora no jogo de Ehrenfeucht-Fraïssé de $k$ rodadas $\mathrm{EF}_k(\mathcal{M}, \mathcal{N})$.

## Definição

Sejam $\mathcal{M}$ e $\mathcal{N}$ $\mathcal{L}$-estruturas.
1. $\mathcal{M}$ e $\mathcal{N}$ são **elementarmente equivalentes** ($\mathcal{M} \equiv \mathcal{N}$) se, para toda $\mathcal{L}$-sentença $\sigma$, $\mathcal{M} \models \sigma \iff \mathcal{N} \models \sigma$.
2. O **posto de quantificadores** $\mathrm{qr} \colon \mathrm{Form}(\mathcal{L}) \to \mathbb{N}$ é definido por $\mathrm{qr}(\alpha) = 0$ para $\alpha$ atômica, $\mathrm{qr}(\neg\varphi) = \mathrm{qr}(\varphi)$, $\mathrm{qr}(\varphi \circ \psi) = \max(\mathrm{qr}(\varphi), \mathrm{qr}(\psi))$ e $\mathrm{qr}(Qx\,\varphi) = \mathrm{qr}(\varphi) + 1$.
3. $\mathcal{M} \equiv_k \mathcal{N}$ se $\mathcal{M} \models \sigma \iff \mathcal{N} \models \sigma$ para todas as $\mathcal{L}$-sentenças $\sigma$ com $\mathrm{qr}(\sigma) \le k$.

## Teorema

**Isomorfismo implica equivalência elementar; recíproca em estruturas finitas.**
1. Se $h \colon \mathcal{M} \to \mathcal{N}$ é um isomorfismo de $\mathcal{L}$-estruturas, então, para toda fórmula $\varphi(x_1, \dots, x_m)$ e toda tupla $\bar{a} \in M^m$, $\mathcal{M} \models \varphi(\bar{a}) \iff \mathcal{N} \models \varphi(h(\bar{a}))$; em particular, $\mathcal{M} \equiv \mathcal{N}$.
2. Se $\mathcal{M}$ é finita e $\mathcal{M} \equiv \mathcal{N}$, então $\mathcal{M} \cong \mathcal{N}$.

## Demonstração

Prove (1) por indução estrutural sobre $\varphi$. A equivariância de termos dá $h(t^{\mathcal{M}}(\bar{a})) = t^{\mathcal{N}}(h(\bar{a}))$, de modo que igualdades e relações atômicas coincidem porque $h$ é uma bijeção que preserva e reflete toda relação. As cláusulas booleanas passam diretamente. Para $\exists y\,\psi(\bar{x}, y)$, $\mathcal{M} \models \exists y\,\psi(\bar{a}, y)$ se e somente se algum $b \in M$ satisfaz $\mathcal{M} \models \psi(\bar{a}, b)$, o que, pela hipótese de indução e pela sobrejetividade de $h$, vale se e somente se algum $b' = h(b) \in N$ satisfaz $\mathcal{N} \models \psi(h(\bar{a}), b')$. Para (2), seja $|M| = n$. Como $\mathcal{M} \models \sigma_{=n}$ (a sentença que afirma cardinalidade exata $n$) e $\mathcal{M} \equiv \mathcal{N}$, obtemos $|N| = n$. Suponha, por contradição, que nenhuma bijeção $h \colon M \to N$ seja um isomorfismo. Para cada uma das $n!$ bijeções $h_i \colon M \to N$, escolha uma única fórmula atômica ou atômica negada $\theta_i(a_1, \dots, a_n)$ verdadeira em $\mathcal{M}$ cuja imagem $\theta_i(h_i(a_1), \dots, h_i(a_n))$ falha em $\mathcal{N}$. Então $\mathcal{M} \models \exists x_1 \dots \exists x_n \bigl(\bigwedge_{r < s} x_r \neq x_s \land \bigwedge_{i=1}^{n!} \theta_i(x_1, \dots, x_n)\bigr)$, enquanto $\mathcal{N}$ falsifica essa sentença porque toda $n$-upla de elementos distintos em $N$ define alguma bijeção $h_i$ — contradizendo $\mathcal{M} \equiv \mathcal{N}$.

## Exemplo resolvido

Compare duas ordens lineares finitas $L_m = (\{1, \dots, m\}, <)$ e $L_n = (\{1, \dots, n\}, <)$ sob posto de quantificadores $k$. Pela análise de Ehrenfeucht-Fraïssé em ordens lineares, $L_m \equiv_k L_n$ vale se e somente se $m = n$ ou ambos $m, n \ge 2^k - 1$. Para $k = 3$, o limiar é $2^3 - 1 = 7$: portanto $L_7 \equiv_3 L_{10}$ (nenhuma sentença de posto de quantificadores $\le 3$ distingue uma cadeia de 7 elementos de uma cadeia de 10 elementos), enquanto $L_6 \not\equiv_3 L_7$ porque uma sentença de posto 3 consegue dividir a cadeia em seu elemento central 4 e afirmar pelo menos 3 elementos de cada lado.

## Contraexemplo

Para estruturas infinitas, a equivalência elementar não implica isomorfismo. Os conjuntos ordenados $(\mathbb{Q}, <)$ e $(\mathbb{R}, <)$ ambos modelam a teoria completa DLO das ordens lineares densas sem extremos, logo $(\mathbb{Q}, <) \equiv (\mathbb{R}, <)$. No entanto, $|\mathbb{Q}| = \aleph_0 < 2^{\aleph_0} = |\mathbb{R}|$, então não existe bijeção — e portanto nenhum isomorfismo — entre eles. Mesmo entre modelos enumeráveis, $(\mathbb{Z}, +, 0)$ e $(\mathbb{Z} \oplus \mathbb{Q}, +, 0)$ não são isomorfos, mas podem ser emparelhados em teorias maiores; de forma ainda mais marcante, qualquer modelo não padrão enumerável de $\mathrm{Th}(\mathbb{N}, +, \cdot, <)$ é elementarmente equivalente a $\mathbb{N}$ sem ser isomorfo a ele.

### Erro comum

Estudantes frequentemente supõem que duas estruturas com a mesma cardinalidade e as mesmas sentenças universais são elementarmente equivalentes. Sentenças universais determinam apenas subestruturas finitas isomorfas (a *idade* da estrutura); por exemplo, $(\mathbb{N}, <)$ e $(\mathbb{Q}, <)$ têm subestruturas finitas idênticas (todas as ordens lineares finitas), mas discordam quanto à sentença de densidade $\forall\exists$ $\forall x\,\forall y\,(x < y \to \exists z\,(x < z \land z < y))$.

## Conceitos relacionados

Esta aula se baseia em Satisfação e verdade de Tarski e em Validade e consequência semântica. Ela fornece a base para Categoricidade em cardinalidades, Imersões e subestruturas elementares e Eliminação de quantificadores.
