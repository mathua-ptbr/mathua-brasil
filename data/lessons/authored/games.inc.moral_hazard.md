# Contratos com risco moral e ação oculta

O risco moral ocorre quando a ação de um agente é inobservável para o principal e o agente arca com menos do que o custo total do esforço. O desenho do contrato deve tornar o esforço alto compatível com os incentivos, vinculando a remuneração a resultados observáveis, como sucesso ou produção. O contrato ótimo equilibra o compartilhamento de risco com os incentivos e pode deixar o agente com uma renda devido à responsabilidade limitada.

## Compatibilidade de incentivos e bônus mínimo

Suponha que o esforço alto produza probabilidade de sucesso de $p_H$ por cento e o esforço baixo produza $p_L$ por cento, com custos de esforço $c_H$ e $c_L$. Um bônus $B$ pago apenas em caso de sucesso dá pagamento esperado $\frac{p}{100}B-c$ sob o nível de esforço com probabilidade $p$. O esforço alto é compatível com os incentivos quando
$$\frac{p_H}{100}B-c_H\ge\frac{p_L}{100}B-c_L,$$
o que se resolve para
$$B\ge\frac{100(c_H-c_L)}{p_H-p_L}.$$
Por exemplo, com $p_H=70$, $p_L=30$, $c_H=12$ e $c_L=4$, o bônus mínimo é $100(8)/40=20$. Em $B=20$ o agente é indiferente e qualquer bônus maior favorece estritamente o esforço alto.

## Lucro esperado do principal

Quando o projeto tem sucesso com probabilidade $p$ por cento, gera valor $V$ em caso de sucesso e o agente recebe bônus $b$ apenas em caso de sucesso, o lucro esperado do principal é
$$E[\pi]=\frac{p}{100}(V-b).$$
Por exemplo, com $p=60$, $V=500$ e $b=80$, o lucro esperado é $0,6(420)=252$. Se o projeto fracassa, nenhum valor é produzido e nenhum bônus é pago, de modo que o principal nada recebe nesse estado. O contrato também deve satisfazer a restrição de participação do agente, caso o agente possa rejeitar o contrato.

## Renda do agente e responsabilidade limitada

Se o bônus só pode ser não negativo (responsabilidade limitada), a utilidade esperada do agente sob esforço alto é
$$u_A=\frac{p}{100}B-c_H.$$
Quando o bônus compatível com os incentivos deixa esse valor estritamente positivo, o agente obtém uma renda informacional. Por exemplo, com $p=50$, $B=40$ e $c_H=10$, a utilidade esperada é $0,5(40)-10=10$. Um contrato que pagasse um salário fixo não dependeria do sucesso, portanto não poderia punir o esforço baixo e induziria ao esforço baixo, a menos que o monitoramento fosse possível.

## Definição

Um problema de risco moral principal-agente tem um principal neutro ao risco que oferece um contrato e um agente que escolhe um esforço inobservável $e\in\{L,H\}$. O esforço determina uma distribuição de probabilidade sobre resultados observáveis; seja $p_e$ a probabilidade de sucesso. O agente tem custo de esforço $c_e$ e utilidade $w-c_e$ com responsabilidade limitada $w\ge0$, se imposta. Um contrato especifica pagamentos contingentes aos resultados observados. Ele é compatível com os incentivos se o agente prefere fracamente $H$ a $L$ e individualmente racional se a utilidade esperada do agente for ao menos sua opção externa.

## Dedução

A utilidade esperada do agente sob probabilidade de sucesso $p_e$ e bônus $B$ é $(p_e/100)B-c_e$. Comparar esforço alto e baixo dá a desigualdade de compatibilidade de incentivos $(p_H/100)B-c_H\ge(p_L/100)B-c_L$. Subtraindo $(p_L/100)B$ de ambos os lados e movendo os custos, obtém-se $((p_H-p_L)/100)B\ge c_H-c_L$, e multiplicando por $100/(p_H-p_L)>0$ obtém-se a fórmula do bônus mínimo. O lucro esperado do principal é $(p_H/100)(V-B)$ quando o agente fornece esforço alto, porque em caso de sucesso o principal fica com $V-B$ e em caso de fracasso fica com zero.

## Exemplo resolvido

Um principal quer que um agente trabalhe arduamente. O esforço alto tem sucesso com probabilidade de 60 por cento a um custo $c_H=8$, enquanto o esforço baixo tem sucesso com probabilidade de 20 por cento a um custo $c_L=2$. A compatibilidade de incentivos exige $(0,6-0,2)B\ge6$, logo $0,4B\ge6$ e $B\ge15$. Se o projeto paga $V=100$ em caso de sucesso e o principal define $B=15$, a utilidade esperada do agente é $0,6(15)-8=1$, deixando uma pequena renda, enquanto o lucro esperado do principal é $0,6(100-15)=51$.

## Contraexemplo

Um salário fixo não pode resolver o risco moral quando o esforço é inobservável e o agente desgosta do esforço. Se o agente recebe o mesmo pagamento independentemente do sucesso, seu pagamento esperado é $w-c_e$, que é estritamente maior sob esforço baixo porque $c_L<c_H$, de modo que o agente escolhe esforço baixo. De modo semelhante, um bônus pequeno demais para satisfazer a desigualdade de incentivos permite que o agente se esquive, mesmo que o sucesso seja valioso para o principal.

### Erro comum

Os estudantes frequentemente multiplicam o bônus total pela probabilidade na comparação de incentivos, mas esquecem de multiplicar ambas as probabilidades pelo mesmo fator, ou omitem os custos de esforço. Escreva as duas utilidades esperadas explicitamente antes de subtrair; a diferença de probabilidades e a diferença de custos então determinam o bônus mínimo de forma clara.

## Conceitos relacionados

Esta aula se baseia em Menus de triagem e seleção adversa.
