# Imunidade coletiva e limiar crítico de vacinação

A imunidade coletiva ocorre quando indivíduos suficientes estão imunes, de modo que cada caso infeccioso, em média, infecta menos de uma nova pessoa. Em uma população homogeneamente misturada, a fração imune crítica é $1-1/R_0$. A vacinação deve atingir essa fração ajustada pela eficácia da vacina, e a cobertura parcial é avaliada pelo número de reprodução efetivo.

## Hipóteses do modelo

Para um patógeno do tipo SIR com número básico de reprodução $R_0>1$ em uma população bem misturada, seja $p\in[0,1]$ a fração imune ou vacinada e $e\in[0,1]$ a eficácia da vacina contra infecção ou transmissão. O número de reprodução efetivo é $R_e=R_0(1-ep)$ sob mistura aleatória e uma vacina do tipo permeável ou tudo-ou-nada com eficácia constante. O modelo ignora a perda de imunidade, a diminuição do efeito de doses de reforço, a heterogeneidade e os tipos de falha vacinal.

## Dedução

### Limiar de imunidade coletiva

Sem vacinação, uma fração imune $p$ reduz a fração suscetível a $1-p$. O número de reprodução efetivo é $R_e=R_0(1-p)$. A imunidade coletiva significa $R_e<1$, logo $R_0(1-p)<1$ e $p>1-\frac{1}{R_0}$. O limiar crítico de imunidade coletiva é $p_c=1-\frac{1}{R_0}$ para $R_0>1$. Isso é o mesmo que a fração imune crítica, dual do limiar de suscetíveis $s_c=1/R_0$. Para $R_0=2$ o limiar é 0,5; para $R_0=5$ é 0,8. Transmissibilidade mais alta exige uma fração imune maior para interromper as cadeias de transmissão.

## Cobertura vacinal e eficácia

Se uma vacina tem eficácia $e<1$ e cobertura $p$, a fração protegida é $ep$ e o número de reprodução efetivo é $R_e=R_0(1-ep)$. Para atingir $R_e<1$ é necessário $1-ep<1/R_0$, logo $ep>1-1/R_0$ e a cobertura crítica é $p_c=\frac{1-1/R_0}{e}$. Se essa expressão exceder um, a meta é inatingível apenas com essa vacina e essa cobertura; medidas adicionais são necessárias. Eficácia perfeita $e=1$ recupera $p_c=1-1/R_0$. Eficácia baixa eleva a cobertura exigida de forma não linear: uma vacina com metade da eficácia precisa cobrir o dobro da fração para atingir a mesma parcela protegida.

## Número de reprodução efetivo após a vacinação

Para qualquer cobertura $p$ e eficácia $e$, o número de reprodução efetivo é $R_e=R_0(1-ep)$. Se $R_e>1$, a população está abaixo da imunidade coletiva e os surtos ainda podem crescer. Se $R_e<1$, a transmissão é subcrítica em expectativa. Por exemplo, com $R_0=3$, cobertura $p=0,7$ e eficácia $e=0,8$, a fração protegida é 0,56 e $R_e=3(1-0,56)=1,32>1$, portanto 70 por cento de cobertura com uma vacina 80 por cento eficaz é insuficiente. A fórmula é linear na cobertura porque a mistura aleatória assume que todo contato de um indivíduo não vacinado tem a mesma probabilidade de ser com uma pessoa protegida.

## Exemplo resolvido

Tome $R_0=4$. O limiar crítico de imunidade coletiva é $p_c=1-1/4=0,75$, ou 75 por cento imune. Com uma vacina de eficácia $e=0,9$, a cobertura exigida é $p_c^{vac}=(1-1/4)/0,9=0,75/0,9\approx 0,8333$, ou 83,33 por cento. Se a cobertura real é $p=0,80$ e a eficácia é 0,90, então $R_e=4(1-0,90\cdot 0,80)=4(1-0,72)=4\cdot 0,28=1,12>1$, logo os surtos ainda podem crescer. Aumentar a cobertura para 0,85 dá $R_e=4(1-0,765)=4\cdot 0,235=0,94<1$.

## Contraexemplo e limitações

A fórmula $p_c=1-1/R_0$ se aplica a uma população homogênea com imunidade vitalícia perfeita. Em populações reais, as taxas de contato são heterogêneas, então o limiar de imunidade coletiva pode ser menor ou maior dependendo de os indivíduos altamente conectados estarem vacinados. Se a imunidade diminui, $R_e$ cresce ao longo do tempo mesmo com cobertura fixa, e o limiar deve ser recalculado com uma duração de imunidade. Se a vacina reduz a gravidade, mas não a suscetibilidade ou a transmissão, ela não contribui para a imunidade coletiva da mesma forma e a fórmula superestima seu efeito sobre $R_e$.

### Erro comum

Os estudantes frequentemente confundem a fração crítica de suscetíveis $1/R_0$ com a fração imune crítica $1-1/R_0$. Outro erro é multiplicar a eficácia no numerador em vez de dividir a cobertura pela eficácia; resolver $R_0(1-e p)=1$ dá $p=(1-1/R_0)/e$. Por fim, podem tratar $R_e$ como uma propriedade fixa do patógeno, em vez de uma quantidade dependente do estado que muda com a cobertura e o comportamento.

## Conceitos relacionados

Esta aula se baseia em $R_0$ e no limiar do modelo SIR. Ela se conecta à política de vacinação, às relações de tamanho final e aos modelos de transmissão estruturados.
