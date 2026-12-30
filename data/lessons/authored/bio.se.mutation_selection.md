# Equilíbrio mutação-seleção e limiar de erro das quasispécies

A mutação introduz constantemente alelos deletérios, enquanto a seleção os remove. No equilíbrio, a frequência de um alelo deletério reflete um balanço entre a entrada por mutação e a perda por seleção. Para vírus de RNA e outros genomas que se replicam, uma taxa de mutação muito alta pode destruir a vantagem da sequência mais apta, produzindo um limiar de erro além do qual a informação genética se perde em uma nuvem de mutantes chamada quasispécie.

## Hipóteses do modelo

Considere uma população grande, sem deriva, com seleção e taxas de mutação constantes e pequenas o suficiente para que mutantes duplos possam ser desprezados. Para a frequência $q$ de um alelo deletério haploide, a mutação do tipo selvagem para o mutante ocorre à taxa $\mu$ por geração e a seleção contra o mutante tem coeficiente $s>0$, dando o equilíbrio $q^*\approx \mu/s$ quando $q$ é pequeno. Para um alelo deletério diploide com coeficiente de dominância $h$, as aptidões dos genótipos são 1, $1-hs$ e $1-s$; para dominância parcial $h>0$ o equilíbrio é $q^*\approx\frac{\mu}{hs}$ na aproximação de seleção fraca. Para o modelo de quasispécies, considere uma sequência mestra com superioridade de aptidão $\sigma>1$ sobre uma nuvem de mutantes, comprimento de genoma $L$ sítios e taxa de mutação igual por sítio $u$; o limiar de erro é $u_c\approx\frac{\ln\sigma}{L}$ por sítio.

## Dedução

### Equilíbrio mutação-seleção haploide

Seja $q$ a frequência de um alelo deletério e $1-q$ a frequência do tipo selvagem. Em uma geração, a mutação converte uma fração $\mu$ dos alelos do tipo selvagem em deletérios, enquanto a seleção reduz a frequência relativa dos alelos deletérios pelo fator $1-s$ em relação ao tipo selvagem. No equilíbrio mutação-seleção, o ganho por mutação $\mu(1-q)$ equilibra a perda por seleção, aproximadamente $s q(1-q)$ para seleção fraca, dando $q^*\approx\mu/s$. Para coeficientes de mutação e seleção pequenos, o equilíbrio exato difere desse termo dominante apenas em ordem superior; no modelo haploide padrão, a frequência de equilíbrio é proporcional a $\mu$ e inversamente proporcional a $s$ quando $\mu\ll s$. A frequência de equilíbrio é proporcional à taxa de mutação e inversamente proporcional ao coeficiente de seleção. Quando $s\to 0$, a seleção não consegue eliminar o alelo e $q^*$ tende a um.

## Dominância parcial diploide e carga de mutação

Em uma população diploide com frequência de alelo deletério $q$ e aptidões $w_{AA}=1$, $w_{Aa}=1-hs$, $w_{aa}=1-s$, em que $h$ é o coeficiente de dominância do alelo deletério, a mutação à taxa $\mu$ por alelo entra na recursão da frequência alélica e a seleção a remove. Para dominância parcial $h>0$, o equilíbrio na aproximação de seleção fraca é $q^*\approx\frac{\mu}{hs}$. Um $h$ menor significa que o alelo é mais recessivo, de modo que a seleção atua fracamente nos heterozigotos e a frequência de equilíbrio é maior. Para um alelo completamente recessivo $h=0$, o balanço dominante é entre mutação e seleção nos homozigotos e dá $q^*\approx\sqrt{\mu/s}$. A diferença mostra que a dominância afeta fortemente a carga de mutação. A aptidão média da população no equilíbrio é $\bar w\approx 1-2\mu$ para dominância parcial quando as mutações são raras, em grande parte independente de $s$ e $h$.

## Limiar de erro de Eigen para quasispécies

No modelo de quasispécies, uma sequência mestra de comprimento de genoma $L$ se replica com superioridade $\sigma$ sobre os mutantes, mas cada sítio replicado sofre mutação com probabilidade $u$. A probabilidade de que uma cópia da sequência mestra seja copiada sem nenhuma mutação é aproximadamente $(1-u)^L\approx e^{-uL}$ para $u$ pequeno. A catástrofe de erro ocorre quando a taxa de mutação é alta o suficiente para que a vantagem efetiva de reprodução da sequência mestra seja superada pela mutação que dela se afasta. A condição de limiar de erro é $\sigma(1-u)^L\approx 1$, o que, para $uL$ pequeno, dá $u_c\approx\frac{\ln\sigma}{L}$ por sítio. Genomas com mais sítios $L$ têm um limiar por sítio menor, o que é uma das razões pelas quais vírus de RNA com polimerases propensas a erros enfrentam limites no comprimento do genoma. Acima de $u_c$, a população se deslocaliza pelo espaço de sequências e a sequência mestra se perde da nuvem de quasispécies.

## Exemplo resolvido

Tome um alelo deletério haploide com taxa de mutação $\mu=2\times 10^{-5}$ e coeficiente de seleção $s=0.02$. Então $q^*\approx\mu/s=2\times 10^{-5}/0.02=10^{-3}$. Expresso em unidades de $10^{-5}$, isso é 100 unidades de $10^{-5}$. Para um alelo diploide parcialmente dominante com o mesmo $\mu=2\times 10^{-5}$, $s=0.02$ e $h=0.5$, $q^*\approx\mu/(hs)=2\times 10^{-5}/(0.5\cdot 0.02)=2\times 10^{-5}/0.01=0.002$, o dobro do valor haploide, porque a seleção contra heterozigotos é apenas metade tão forte. Para uma quasispécie com superioridade $\sigma=4$ e comprimento de genoma $L=200$, o limiar de erro por sítio é $u_c\approx\ln 4/200=1.3863/200\approx 0.00693$, ou 6,93 em unidades de $10^{-3}$ por sítio.

## Contraexemplo e limitações

As aproximações $q^*=\mu/s$ e $q^*=\mu/(hs)$ supõem taxa de mutação pequena e seleção fraca; quando $\mu$ é comparável a $s$ ou os coeficientes de seleção são grandes, a recursão exata deve ser usada. Alelos recessivos exigem o balanço com raiz quadrada $\sqrt{\mu/s}$ e a fórmula de dominância parcial falha gravemente em $h=0$. A fórmula do limiar de erro de Eigen $\ln\sigma/L$ usa taxas de mutação iguais por sítio e uma única sequência mestra; paisagens de aptidão acidentadas e recombinação alteram o limiar. Tratar a quasispécie como uma única sequência em vez de uma nuvem de mutações leva a previsões erradas para populações virais. Por fim, o equilíbrio mutação-seleção sem deriva supõe população infinita; em populações pequenas, a deriva pode fixar alelos deletérios por acaso.

### Erro comum

Os estudantes frequentemente aplicam $q^*=\mu/(hs)$ a um alelo completamente recessivo $h=0$, o que zera o denominador e prevê frequência infinita. O balanço recessivo correto dá $q^*\approx\sqrt{\mu/s}$. Outro erro é escrever o limiar de erro como $\ln\sigma\cdot L$ em vez de dividir por $L$; genomas mais longos devem ter um limiar por sítio menor, não maior. Por fim, podem confundir taxa de mutação por genoma com taxa de mutação por sítio ao aplicar $\ln\sigma/L$.

## Conceitos relacionados

Esta aula se baseia em seleção natural e equilíbrio de Hardy-Weinberg. Ela leva à evolução viral, aos relógios moleculares e aos modelos de genética de populações para carga genética.
