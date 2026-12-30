# Calor, energia interna e a primeira lei

O trabalho mecânico não é o único canal pelo qual um corpo macroscópico troca energia com o ambiente; a energia também atravessa uma fronteira diatérmica na forma de calor, impulsionada por uma diferença de temperatura. A primeira lei da termodinâmica unifica calor e trabalho mecânico em um único princípio de conservação ao introduzir a energia interna $U$, uma função de estado que abrange todas as energias cinéticas e potenciais microscópicas do sistema. Ela vale universalmente, tanto para processos reversíveis quanto irreversíveis.

## Balanço de energia em processos termodinâmicos

Para qualquer sistema fechado que transita entre dois estados de equilíbrio, a variação da energia interna é igual ao calor líquido absorvido pelo sistema menos o trabalho líquido realizado pelo sistema:
$$\Delta U = Q - W.$$
Em nossa convenção de sinais, $Q > 0$ significa que o calor flui para dentro do sistema, $Q < 0$ significa que o calor sai do sistema, $W > 0$ significa que o sistema realiza trabalho sobre a vizinhança e $W < 0$ significa que se realiza trabalho sobre o sistema.

## Independência do caminho da energia interna

Embora $Q$ e $W$ dependam individualmente do caminho termodinâmico, sua diferença $Q - W$ depende apenas do estado inicial $i$ e do estado final $f$. Assim, para quaisquer dois caminhos $A$ e $B$ que ligam $i$ a $f$,
$$Q_A - W_A = U_f - U_i = Q_B - W_B.$$
Isso torna $dU$ um diferencial exato ($\oint dU = 0$), enquanto $\delta Q$ e $\delta W$ são diferenciais inexatos cujos valores dependem da trajetória intermediária.

## Conservação de energia em ciclo fechado

Ao longo de qualquer ciclo fechado que retorna ao estado inicial, a variação líquida da energia interna se anula:
$$\Delta U_{\text{ciclo}} = 0 \implies Q_{\text{liq}} = W_{\text{liq}}.$$
Consequentemente, uma máquina cíclica não pode produzir trabalho mecânico líquido sem absorver uma quantidade igual de calor líquido da vizinhança.

## Definição

A **energia interna** $U$ (unidade SI: joule, $\text{J}$; dimensão $\text{M L}^2\text{T}^{-2}$) é a função de estado extensiva que representa a energia microscópica total de um sistema em seu referencial de repouso do centro de massa. O **calor** $Q$ ($\text{J}$) é a energia transferida através de uma fronteira devido a uma diferença de temperatura. A **primeira lei** afirma $dU = \delta Q - \delta W$ na forma diferencial e $\Delta U = Q - W$ na forma finita, com $W = \int P\,dV$ para trabalho mecânico quase estático na fronteira.

## Dedução

Os experimentos da roda de pás de Joule estabeleceram que o trabalho adiabático $W_{\text{ad}}$ necessário para levar um sistema termicamente isolado do estado $i$ ao estado $f$ depende apenas dos extremos $i$ e $f$, independentemente de o trabalho ser mecânico, elétrico ou de agitação. Essa propriedade de depender apenas dos extremos define a função de estado $U$ por meio de $U_f - U_i = -W_{\text{ad}}$. Quando a mesma transição $i \to f$ é realizada de forma não adiabática com trabalho medido $W \neq W_{\text{ad}}$, a discrepância de energia é definida como o calor absorvido:
$$Q \equiv (U_f - U_i) + W = \Delta U + W.$$
Reorganizando, obtém-se $\Delta U = Q - W$. Como $U$ é definida puramente pelos extremos de equilíbrio, a lei se aplica igualmente a etapas reversíveis quase estáticas e a processos irreversíveis violentos.

## Exemplo resolvido

Ao longo do caminho $A$ do estado $i$ ao estado $f$, um gás absorve $Q_A = 950\text{ J}$ de calor e realiza $W_A = 350\text{ J}$ de trabalho. Ao longo de um caminho diferente $B$ que conecta os mesmos estados $i$ e $f$, o gás realiza $W_B = 220\text{ J}$ de trabalho. Determine $\Delta U$ e o calor $Q_B$.

Pelo caminho $A$,
$$\Delta U = Q_A - W_A = 950\text{ J} - 350\text{ J} = 600\text{ J}.$$
Como $U$ é uma função de estado, $\Delta U$ ao longo do caminho $B$ também é $600\text{ J}$. Portanto
$$Q_B = \Delta U + W_B = 600\text{ J} + 220\text{ J} = 820\text{ J}.$$
Verificação dimensional: todos os termos estão em joules ($\text{J}$), e o menor trabalho realizado no caminho $B$ exige uma quantidade correspondentemente menor de calor fornecido para atingir o mesmo $\Delta U$.

## Casos limites e validade

Em um sistema isolado ($Q = 0$ e $W = 0$), a primeira lei se reduz a $\Delta U = 0$, recuperando a conservação da energia total. Em um recipiente rígido ($W = 0$), $\Delta U = Q$, de modo que todo o calor fornecido eleva diretamente a energia interna. Para sistemas abertos que trocam matéria através das fronteiras, a forma para sistema fechado deve ser generalizada para incluir fluxos de entalpia e potencial químico ($dU = \delta Q - \delta W + \mu\,dN$).

### Erro comum

Muitos livros de química definem $W_{\text{sobre}}$ como o trabalho realizado *sobre* o sistema e escrevem $\Delta U = Q + W_{\text{sobre}}$, enquanto livros de física definem $W$ como o trabalho realizado *pelo* sistema e escrevem $\Delta U = Q - W$. Misturar as duas convenções no mesmo problema inverte o sinal de $W$ e produz um $\Delta U$ errado. Sempre declare a convenção de sinais antes de substituir os números.

## Conceitos relacionados

Esta aula se apoia em Trabalho quase estático e diagramas indicadores e em Trabalho mecânico e o teorema trabalho-energia. Ela fundamenta Capacidades térmicas a volume e pressão constantes, Processos isotérmicos e trabalho reversível, Condução, convecção e difusão térmica, Segunda lei da termodinâmica: Kelvin e Clausius, Identidade termodinâmica fundamental e Energia interna em meios contínuos e dissipação viscosa.
