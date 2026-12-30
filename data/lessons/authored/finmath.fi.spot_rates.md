# Curva de juros zero-cupom e bootstrapping

As taxas spot zero-cupom precificam pagamentos únicos em cada vencimento e definem a curva de desconto usada em toda a renda fixa. Como a maioria dos títulos negociados paga cupons, as taxas spot em vencimentos mais longos são recuperadas sequencialmente por bootstrapping a partir de preços de títulos ao par ou com cupom, usando as taxas mais curtas já conhecidas.

## Curva de juros zero-cupom e bootstrapping: definição e hipóteses

Seja $s_t>-1$ a taxa spot efetiva anual para um pagamento zero-cupom no vencimento $t\ge 0$. O fator de desconto spot é
$$d_t=\frac{1}{(1+s_t)^t}$$
e um título zero-cupom que paga valor de face $F$ em $t$ tem preço $P_t=F d_t$. A curva $\{s_t\}$ deve produzir fatores de desconto consistentes com todo título sem risco de inadimplência negociado: para um título com cupom anual $cF$ e preço $P$,
$$P=\sum_{t=1}^{n}\frac{cF}{(1+s_t)^t}+\frac{F}{(1+s_n)^n}.$$
O bootstrapping resolve essa equação para $s_n$ depois que as taxas mais curtas $s_1,\dots,s_{n-1}$ são conhecidas. O procedimento pressupõe ausência de arbitragem, fluxos de caixa sem risco de inadimplência, capitalização anual e uma única curva de desconto. Em $t=0$ o fator de desconto é 1; se todas as taxas spot forem iguais a uma constante $s$, a curva é plana e todo título com cupom rende $s$.

## Curva de juros zero-cupom e bootstrapping: dedução e fórmulas centrais

Para um título ao par de dois anos com valor de face de 100 dólares e taxa de cupom anual $c$, o preço é igual a 100 dólares e os fluxos de caixa são $100c$ no primeiro ano e $100(1+c)$ no segundo ano. A taxa spot de um ano $s_1$ já é conhecida, então
$$100=\frac{100c}{1+s_1}+\frac{100(1+c)}{(1+s_2)^2}.$$
Isolando o preço zero-cupom desconhecido, obtém-se
$$(1+s_2)^2=\frac{100(1+c)}{100-\frac{100c}{1+s_1}},$$
e extraindo a raiz quadrada positiva obtém-se $s_2$. Para um vencimento mais longo, a mesma lógica subtrai os valores presentes dos cupons anteriores e resolve para o fator de desconto final $d_n$. A recursão geral é $d_n=(P-\sum_{t<n}cF d_t)/(F(1+c))$, seguida de $s_n=d_n^{-1/n}-1$.

## Curva de juros zero-cupom e bootstrapping: exemplo resolvido e casos-limite

Suponha que a taxa spot de um ano seja 4 por cento e que um título ao par de dois anos com valor de face de 100 dólares pague cupom anual de 5 por cento. Então
$$(1+s_2)^2=\frac{105}{100-\frac{5}{1.04}}=\frac{105}{95.1923}\approx 1.10303,$$
logo $s_2\approx 5,03$ por cento. Observe que a taxa spot de dois anos é ligeiramente superior ao cupom ao par de 5 por cento e superior à taxa do primeiro ano, o que reflete a curva com inclinação ascendente. Como verificação de fronteira, se a taxa de um ano também fosse 5 por cento, a equação do título ao par daria $s_2=5$ por cento exatamente, e uma curva plana em qualquer nível $s$ precifica todo título ao par em 100 com $s_t=s$.

## Contraexemplo e armadilhas comuns

A afirmação de que o rendimento até o vencimento de um título com cupom é igual à taxa spot em seu vencimento é falsa quando a curva não é plana. Um título de dois anos com cupom de 8 por cento precificado a partir das taxas spot $s_1=3$ por cento e $s_2=7$ por cento tem um único rendimento que é uma média ponderada das duas taxas spot, e não 7 por cento, e descontar ambos os cupons por esse único rendimento reproduz o preço, mas precifica incorretamente cada fluxo de caixa datado. Usar o cupom ao par como proxy da taxa zero também precificaria incorretamente um título zero-cupom com vencimento na mesma data.

### Erro comum

Um erro comum é tratar o rendimento de um título com cupom como a taxa zero-cupom para o seu vencimento. Outro erro no bootstrapping é descontar todos os cupons com a taxa final desconhecida, o que cria uma equação circular. Desconte sempre os cupons anteriores usando as taxas spot já obtidas por bootstrapping antes de resolver para o próximo fator de desconto, e mantenha a convenção de capitalização consistente com as taxas cotadas.

## Conceitos relacionados

Esta aula se baseia na precificação de títulos e nos fatores de desconto a partir da capitalização. Ela fornece a curva zero para taxas a termo, swaps de taxas de juros, notas de taxa flutuante e os modelos de taxa curta que descrevem como toda a curva evolui.
